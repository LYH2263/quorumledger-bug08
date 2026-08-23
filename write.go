package quorumledger

import (
    "context"
    "fmt"
)

// Append 提交写入；本地算一票，其余票需通过 AckWrite 收集。
func (e *Engine) Append(ctx context.Context, key string, value []byte) (*WriteResult, error) {
    if err := ctx.Err(); err != nil {
        return nil, err
    }
    e.mu.Lock()
    defer e.mu.Unlock()
    if e.closed {
        return nil, ErrClosed
    }
    if e.idx.Count() >= e.opts.MaxEntries {
        return nil, fmt.Errorf("%w: capacity", ErrInvalid)
    }
    ent, err := e.appendLocal(key, value, e.opts.ReplicaID)
    if err != nil {
        return nil, err
    }
    if e.audit != nil {
        _ = e.audit.Log("append", key)
    }
    committed := ent.Phase == PhaseCommitted
    if !committed {
        e.metrics.Fail()
    } else {
        e.metrics.OK()
    }
    return &WriteResult{
        Seq:       ent.Seq,
        Phase:     ent.Phase,
        Acks:      ent.Acks,
        Needed:    ent.Needed,
        Committed: committed,
    }, nil
}

// AppendWithReplicaAcks 模拟一次性收集多副本确认（管理/测试用）。
func (e *Engine) AppendWithReplicaAcks(ctx context.Context, key string, value []byte, replicaIDs []string) (*WriteResult, error) {
    res, err := e.Append(ctx, key, value)
    if err != nil {
        return nil, err
    }
    if res.Committed {
        return res, nil
    }
    e.mu.Lock()
    defer e.mu.Unlock()
    ent, ok := e.idx.GetSeq(res.Seq)
    if !ok {
        return res, nil
    }
    for _, rid := range replicaIDs {
        if rid == e.opts.ReplicaID {
            continue
        }
        acks, _ := e.acks.Ack(rid, res.Seq)
        ent.Acks = acks
        raw := e.idx.bySeq[res.Seq]
        raw.Acks = acks
        if promoted, ok := e.promoteIfReady(res.Seq); ok {
            res.Phase = promoted.Phase
            res.Acks = promoted.Acks
            res.Committed = true
            if e.disk != nil {
                _ = e.disk.PutEntry(entryToRecord(promoted))
            }
            break
        }
    }
    if res.Committed {
        e.metrics.OK()
    }
    return res, nil
}

// ReplicatePush 接收对等方推送的待确认条目。
func (e *Engine) ReplicatePush(ent Entry) error {
    e.mu.Lock()
    defer e.mu.Unlock()
    if e.closed {
        return ErrClosed
    }
    cp := cloneEntry(&ent)
    if err := e.idx.Put(cp); err != nil {
        return err
    }
    if cp.Seq > e.nextSeq {
        e.nextSeq = cp.Seq
    }
    _, _ = e.acks.Ack(e.opts.ReplicaID, cp.Seq)
    if promoted, _ := e.promoteIfReady(cp.Seq); promoted != nil && e.disk != nil {
        _ = e.disk.PutEntry(entryToRecord(promoted))
    }
    return nil
}
