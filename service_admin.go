package quorumledger

import "fmt"

// TouchReplica 更新副本健康与序号。
func (e *Engine) TouchReplica(id string, lastSeq uint64, healthy bool) error {
    e.mu.Lock()
    defer e.mu.Unlock()
    if e.closed {
        return ErrClosed
    }
    if err := e.replicas.Touch(id, lastSeq, healthy); err != nil {
        return err
    }
    e.replicas.UpdateLag(e.idx.MaxSeq())
    return nil
}

// RemoveReplica 移除副本并重算法定人数。
func (e *Engine) RemoveReplica(id string) error {
    e.mu.Lock()
    defer e.mu.Unlock()
    if e.closed {
        return ErrClosed
    }
    if _, ok := e.replicas.Get(id); !ok {
        return fmt.Errorf("%w: %s", ErrReplica, id)
    }
    delete(e.replicas.peers, id)
    e.recalcQuorum()
    return nil
}

// ForceCommit 管理用途：在确认数不足时强制提交（测试/恢复）。
func (e *Engine) ForceCommit(seq uint64) (*Entry, error) {
    e.mu.Lock()
    defer e.mu.Unlock()
    if e.closed {
        return nil, ErrClosed
    }
    _, ok := e.idx.GetSeq(seq)
    if !ok {
        return nil, ErrNotFound
    }
    raw := e.idx.bySeq[seq]
    raw.Phase = PhaseCommitted
    raw.CommitAt = e.opts.Clock.Now()
    raw.Acks = raw.Needed
    e.idx.MarkCommitted(seq)
    e.acks.Clear(seq)
    if e.disk != nil {
        _ = e.disk.PutEntry(entryToRecord(raw))
    }
    return cloneEntry(raw), nil
}
