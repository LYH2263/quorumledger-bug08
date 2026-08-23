package quorumledger

import (
	"fmt"
	"sort"

	"github.com/LYH2263/go-quorumledger/internal/clone"
)

// entryIndex 维护 seq 有序索引与 key 最新映射。
type entryIndex struct {
	bySeq  map[uint64]*Entry
	order  []uint64
	latest map[string]uint64
	// latestCommitted 记录每个 key 最高已提交序号，
	// 保证已提交读不被更新的 pending 条目遮蔽。
	latestCommitted map[string]uint64
}

func newEntryIndex() *entryIndex {
	return &entryIndex{
		bySeq:           make(map[uint64]*Entry),
		latest:          make(map[string]uint64),
		latestCommitted: make(map[string]uint64),
	}
}

func (idx *entryIndex) Put(e *Entry) error {
	if e == nil || e.Seq == 0 {
		return fmt.Errorf("%w: empty entry", ErrInvalid)
	}
	if _, ok := idx.bySeq[e.Seq]; ok {
		return fmt.Errorf("%w: seq %d", ErrDuplicate, e.Seq)
	}
	cp := cloneEntry(e)
	idx.bySeq[e.Seq] = cp
	idx.order = append(idx.order, e.Seq)
	sort.Slice(idx.order, func(i, j int) bool { return idx.order[i] < idx.order[j] })
	prev, ok := idx.latest[e.Key]
	if !ok || e.Seq >= prev {
		idx.latest[e.Key] = e.Seq
	}
	if cp.Phase == PhaseCommitted {
		idx.markCommitted(cp)
	}
	return nil
}

// markCommitted 登记某 seq 为已提交，刷新对应 key 的已提交最新指针。
func (idx *entryIndex) markCommitted(e *Entry) {
	prev, ok := idx.latestCommitted[e.Key]
	if !ok || e.Seq >= prev {
		idx.latestCommitted[e.Key] = e.Seq
	}
}

// MarkCommitted 在条目由 pending 提升为 committed 后调用，
// 同步已提交最新指针。调用方负责设置 Phase，本函数只维护指针。
func (idx *entryIndex) MarkCommitted(seq uint64) {
	e, ok := idx.bySeq[seq]
	if !ok {
		return
	}
	idx.markCommitted(e)
}

func (idx *entryIndex) GetSeq(seq uint64) (*Entry, bool) {
	e, ok := idx.bySeq[seq]
	if !ok {
		return nil, false
	}
	return cloneEntry(e), true
}

func (idx *entryIndex) LatestKey(key string, minPhase Phase) (*Entry, bool) {
	var seq uint64
	var ok bool
	if minPhase == PhaseCommitted {
		// 已提交读只看已提交指针，pending 条目不参与遮蔽。
		seq, ok = idx.latestCommitted[key]
	} else {
		seq, ok = idx.latest[key]
	}
	if !ok {
		return nil, false
	}
	e, ok := idx.bySeq[seq]
	if !ok {
		return nil, false
	}
	if minPhase == PhaseCommitted && e.Phase != PhaseCommitted {
		return nil, false
	}
	return cloneEntry(e), true
}

func (idx *entryIndex) Range(from, to uint64) []*Entry {
	out := make([]*Entry, 0)
	for _, seq := range idx.order {
		if seq < from {
			continue
		}
		if to > 0 && seq > to {
			break
		}
		out = append(out, cloneEntry(idx.bySeq[seq]))
	}
	return out
}

func (idx *entryIndex) Count() int { return len(idx.order) }

func (idx *entryIndex) PendingCount() int {
	n := 0
	for _, seq := range idx.order {
		if idx.bySeq[seq].Phase == PhasePending {
			n++
		}
	}
	return n
}

func (idx *entryIndex) MaxSeq() uint64 {
	if len(idx.order) == 0 {
		return 0
	}
	return idx.order[len(idx.order)-1]
}

func cloneEntry(e *Entry) *Entry {
	if e == nil {
		return nil
	}
	return &Entry{
		Seq:       e.Seq,
		Key:       e.Key,
		Value:     clone.Bytes(e.Value),
		Phase:     e.Phase,
		Ballot:    e.Ballot,
		Acks:      e.Acks,
		Needed:    e.Needed,
		Writer:    e.Writer,
		CreatedAt: e.CreatedAt,
		CommitAt:  e.CommitAt,
	}
}
