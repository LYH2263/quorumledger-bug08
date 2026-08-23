package quorumledger

import (
	"context"
	"fmt"
)

// SyncFromPeer 从对等副本描述的位置拉取缺口（由调用方提供条目批次）。
func (e *Engine) SyncFromPeer(ctx context.Context, peerID string, entries []Entry) (*SyncReport, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil, ErrClosed
	}
	peer, ok := e.replicas.Get(peerID)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrReplica, peerID)
	}
	head := e.idx.MaxSeq()
	report := &SyncReport{
		PeerID:    peerID,
		FromSeq:   peer.LastSeq + 1,
		LagBefore: int(head - peer.LastSeq),
	}
	var maxSeq uint64 = peer.LastSeq
	for i := range entries {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		ent := entries[i]
		if ent.Seq <= peer.LastSeq {
			continue
		}
		if head > 0 && ent.Seq > head+1 {
			return report, fmt.Errorf("%w: seq %d", ErrSyncGap, ent.Seq)
		}
		cp := cloneEntry(&ent)
		if err := e.idx.Put(cp); err != nil {
			return report, err
		}
		report.Pulled++
		if ent.Seq > maxSeq {
			maxSeq = ent.Seq
		}
		if ent.Seq > e.nextSeq {
			e.nextSeq = ent.Seq
		}
		if ent.Phase == PhaseCommitted && e.disk != nil {
			_ = e.disk.PutEntry(entryToRecord(cp))
		}
	}
	report.ToSeq = maxSeq
	_ = e.replicas.Touch(peerID, maxSeq, true)
	e.replicas.UpdateLag(e.idx.MaxSeq())
	report.LagAfter = int(e.idx.MaxSeq() - maxSeq)
	return report, nil
}

// ExportFrom 导出从某序号起的条目供对等方拉取。
func (e *Engine) ExportFrom(fromSeq uint64, limit int) []Entry {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil
	}
	raw := e.idx.Range(fromSeq, 0)
	if limit > 0 && len(raw) > limit {
		raw = raw[:limit]
	}
	out := make([]Entry, len(raw))
	for i, ent := range raw {
		cp := *ent
		cp.Value = append([]byte(nil), ent.Value...)
		out[i] = cp
	}
	return out
}

// PlanSync 计算建议的同步起点。
func (e *Engine) PlanSync(peerID string) (uint64, int, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	peer, ok := e.replicas.Get(peerID)
	if !ok {
		return 0, 0, fmt.Errorf("%w: %s", ErrReplica, peerID)
	}
	head := e.idx.MaxSeq()
	lag := int(head - peer.LastSeq)
	return peer.LastSeq + 1, lag, nil
}
