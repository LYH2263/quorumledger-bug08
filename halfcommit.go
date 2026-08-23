package quorumledger

import "time"

// promoteIfReady 在达到法定人数后将 pending 提升为 committed。
func (e *Engine) promoteIfReady(seq uint64) (*Entry, bool) {
    ent, ok := e.idx.GetSeq(seq)
    if !ok {
        return nil, false
    }
    if ent.Phase == PhaseCommitted {
        return ent, true
    }
    acks := e.acks.Count(seq)
    ent.Acks = acks
    if !HasWriteQuorum(acks, ent.Needed) {
        return ent, false
    }
    ent.Phase = PhaseCommitted
    ent.CommitAt = e.opts.Clock.Now()
    raw := e.idx.bySeq[seq]
    raw.Phase = PhaseCommitted
    raw.Acks = acks
    raw.CommitAt = ent.CommitAt
    e.idx.MarkCommitted(seq)
    e.acks.Clear(seq)
    e.metrics.OK()
    if e.audit != nil {
        _ = e.audit.Log("commit", ent.Key)
    }
    return ent, true
}

// HalfVisibleEntries 返回当前半提交可见的条目列表。
func (e *Engine) HalfVisibleEntries(limit int) []*Entry {
    e.mu.Lock()
    defer e.mu.Unlock()
    if e.closed {
        return nil
    }
    out := make([]*Entry, 0)
    for _, seq := range e.idx.order {
        ent := e.idx.bySeq[seq]
        if ent.Phase != PhasePending && ent.Phase != PhaseCommitted {
            continue
        }
        if ent.Phase == PhasePending || ent.Phase == PhaseCommitted {
            out = append(out, cloneEntry(ent))
        }
        if limit > 0 && len(out) >= limit {
            break
        }
    }
    return out
}

// PendingSummary 汇总半提交队列。
type PendingSummary struct {
    Count   int
    Oldest  time.Time
    Newest  time.Time
    MaxLag  int
}

func (e *Engine) PendingSummary() PendingSummary {
    e.mu.Lock()
    defer e.mu.Unlock()
    var sum PendingSummary
    for _, seq := range e.idx.order {
        ent := e.idx.bySeq[seq]
        if ent.Phase != PhasePending {
            continue
        }
        sum.Count++
        if sum.Oldest.IsZero() || ent.CreatedAt.Before(sum.Oldest) {
            sum.Oldest = ent.CreatedAt
        }
        if sum.Newest.IsZero() || ent.CreatedAt.After(sum.Newest) {
            sum.Newest = ent.CreatedAt
        }
        lag := ent.Needed - ent.Acks
        if lag > sum.MaxLag {
            sum.MaxLag = lag
        }
    }
    return sum
}
