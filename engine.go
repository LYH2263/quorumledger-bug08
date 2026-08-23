package quorumledger

import (
	"fmt"
	"sync"

	"github.com/LYH2263/go-quorumledger/internal/audit"
	"github.com/LYH2263/go-quorumledger/internal/clone"
	"github.com/LYH2263/go-quorumledger/internal/metrics"
	"github.com/LYH2263/go-quorumledger/internal/store"
	"github.com/LYH2263/go-quorumledger/internal/validate"
)

// Engine 是法定人数记账核心。
type Engine struct {
	mu       sync.Mutex
	closed   bool
	opts     Options
	idx      *entryIndex
	acks     *ackTracker
	ballot   *BallotBox
	replicas *replicaRegistry
	nextSeq  uint64
	audit    *audit.Logger
	metrics  metrics.Counters
	disk     store.Store
}

// New 构造引擎。
func New(opts Options) (*Engine, error) {
	opts = opts.withDefaults()
	e := &Engine{
		opts:     opts,
		idx:      newEntryIndex(),
		ballot:   NewBallotBox(),
		replicas: newReplicaRegistry(opts.ReplicaID),
	}
	total := 1 + e.replicas.Count()
	needed := EffectiveWriteQuorum(opts, total)
	e.acks = newAckTracker(needed)
	if opts.DataDir != "" {
		st, err := store.OpenDir(opts.DataDir)
		if err != nil {
			return nil, err
		}
		e.disk = st
	}
	if opts.AuditPath != "" {
		al, err := audit.Open(opts.AuditPath)
		if err != nil {
			return nil, err
		}
		e.audit = al
	}
	return e, nil
}

func (e *Engine) recalcQuorum() {
	total := 1 + e.replicas.Count()
	needed := EffectiveWriteQuorum(e.opts, total)
	e.acks.SetNeeded(needed)
}

// RegisterReplica 注册远端副本。
func (e *Engine) RegisterReplica(info ReplicaInfo) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrClosed
	}
	if err := e.replicas.Register(info); err != nil {
		return err
	}
	e.recalcQuorum()
	if e.audit != nil {
		_ = e.audit.Log("replica+", info.ID)
	}
	return nil
}

// AckWrite 副本对某 seq 写入的确认。
func (e *Engine) AckWrite(replicaID string, seq uint64, ballot uint64) (*Entry, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil, ErrClosed
	}
	if !e.ballot.Accept(ballot) {
		return nil, ErrStaleBallot
	}
	ent, ok := e.idx.GetSeq(seq)
	if !ok {
		return nil, ErrNotFound
	}
	if ent.Ballot != ballot {
		return nil, ErrStaleBallot
	}
	acks, _ := e.acks.Ack(replicaID, seq)
	ent.Acks = acks
	raw := e.idx.bySeq[seq]
	raw.Acks = acks
	promoted, _ := e.promoteIfReady(seq)
	if promoted != nil {
		if e.disk != nil {
			_ = e.disk.PutEntry(entryToRecord(promoted))
		}
		return cloneEntry(promoted), nil
	}
	return ent, nil
}

// ImportEntry 用于副本同步导入条目（已提交或带确认计数）。
func (e *Engine) ImportEntry(ent Entry) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrClosed
	}
	if ent.Seq == 0 {
		return fmt.Errorf("%w: seq", ErrInvalid)
	}
	if ent.Seq <= e.nextSeq && e.idx.Count() > 0 {
		if _, ok := e.idx.GetSeq(ent.Seq); ok {
			return nil
		}
	}
	if ent.Seq > e.nextSeq {
		e.nextSeq = ent.Seq
	}
	cp := cloneEntry(&ent)
	if err := e.idx.Put(cp); err != nil {
		return err
	}
	if cp.Phase == PhaseCommitted && e.disk != nil {
		_ = e.disk.PutEntry(entryToRecord(cp))
	}
	e.replicas.UpdateLag(e.idx.MaxSeq())
	return nil
}

// Stats 返回运行统计。
func (e *Engine) Stats() Stats {
	e.mu.Lock()
	defer e.mu.Unlock()
	pending := e.idx.PendingCount()
	total := e.idx.Count()
	return Stats{
		Entries:     total,
		Pending:     pending,
		Committed:   total - pending,
		Replicas:    e.replicas.Count(),
		WritesOK:    e.metrics.OKCount(),
		WritesWait:  e.metrics.FailCount(),
		ReadsOK:     e.metrics.DropCount(),
		SyncRuns:    0,
		LastSeq:     e.idx.MaxSeq(),
		QuorumWrite: e.acks.Needed(),
		QuorumRead:  EffectiveReadQuorum(e.opts, 1+e.replicas.Count()),
	}
}

// Definition 导出集群定义。
func (e *Engine) Definition() Definition {
	e.mu.Lock()
	defer e.mu.Unlock()
	return Definition{
		ClusterID:   e.opts.ClusterID,
		ReplicaID:   e.opts.ReplicaID,
		WriteQuorum: e.acks.Needed(),
		ReadQuorum:  EffectiveReadQuorum(e.opts, 1+e.replicas.Count()),
		Replicas:    e.replicas.List(),
		UpdatedAt:   e.opts.Clock.Now(),
	}
}

// Snapshot 持久化索引到磁盘。
func (e *Engine) Snapshot(path string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrClosed
	}
	recs := make([]store.EntryRecord, 0)
	for _, ent := range e.idx.Range(0, 0) {
		recs = append(recs, entryToRecord(ent))
	}
	snap := store.Snapshot{
		ClusterID: e.opts.ClusterID,
		ReplicaID: e.opts.ReplicaID,
		NextSeq:   e.nextSeq,
		Entries:   recs,
	}
	return store.SaveSnapshot(path, snap)
}

// Restore 从快照恢复。
func (e *Engine) Restore(path string) error {
	snap, err := store.LoadSnapshot(path)
	if err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.idx = newEntryIndex()
	for _, rec := range snap.Entries {
		if err := e.idx.Put(recordToEntry(rec)); err != nil {
			return err
		}
	}
	if snap.NextSeq > e.nextSeq {
		e.nextSeq = snap.NextSeq
	}
	return nil
}

func (e *Engine) appendLocal(key string, value []byte, writer string) (*Entry, error) {
	if err := validate.NonEmpty("key", key); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	e.nextSeq++
	ballot := e.ballot.Next()
	needed := e.acks.Needed()
	ent := &Entry{
		Seq:       e.nextSeq,
		Key:       key,
		Value:     clone.Bytes(value),
		Phase:     PhasePending,
		Ballot:    ballot,
		Acks:      1,
		Needed:    needed,
		Writer:    writer,
		CreatedAt: e.opts.Clock.Now(),
	}
	if err := e.idx.Put(ent); err != nil {
		return nil, err
	}
	_, _ = e.acks.Ack(e.opts.ReplicaID, ent.Seq)
	promoted, _ := e.promoteIfReady(ent.Seq)
	if promoted != nil {
		return cloneEntry(promoted), nil
	}
	return cloneEntry(ent), nil
}

func entryToRecord(e *Entry) store.EntryRecord {
	return store.EntryRecord{
		Seq: e.Seq, Key: e.Key, Value: clone.Bytes(e.Value),
		Phase: string(e.Phase), Ballot: e.Ballot, Acks: e.Acks, Needed: e.Needed,
		Writer: e.Writer, CreatedAt: e.CreatedAt, CommitAt: e.CommitAt,
	}
}

func recordToEntry(r store.EntryRecord) *Entry {
	return &Entry{
		Seq: r.Seq, Key: r.Key, Value: clone.Bytes(r.Value),
		Phase: Phase(r.Phase), Ballot: r.Ballot, Acks: r.Acks, Needed: r.Needed,
		Writer: r.Writer, CreatedAt: r.CreatedAt, CommitAt: r.CommitAt,
	}
}
