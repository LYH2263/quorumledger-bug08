package quorumledger

import (
    "context"
    "fmt"
)

// Read 按一致性级别读取某键最新值。
func (e *Engine) Read(ctx context.Context, key string, level ReadConsistency) (*ReadResult, error) {
    if err := ctx.Err(); err != nil {
        return nil, err
    }
    if level == "" {
        level = ReadCommitted
    }
    if level == ReadHalf && !e.opts.AllowHalfRead {
        return nil, fmt.Errorf("%w: half disabled", ErrReadLevel)
    }
    e.mu.Lock()
    defer e.mu.Unlock()
    if e.closed {
        return nil, ErrClosed
    }
    minPhase := VisiblePhase(level)
    ent, ok := e.idx.LatestKey(key, minPhase)
    if !ok {
        return &ReadResult{Key: key, Found: false, Consistency: level}, nil
    }
    if !EntryVisible(ent, level) {
        return &ReadResult{Key: key, Found: false, Consistency: level}, nil
    }
    e.metrics.Drop()
    return &ReadResult{
        Key:         key,
        Value:       ent.Value,
        Seq:         ent.Seq,
        Phase:       ent.Phase,
        Found:       true,
        Consistency: level,
    }, nil
}

// ReadSeq 按序号读取单条。
func (e *Engine) ReadSeq(ctx context.Context, seq uint64) (*Entry, error) {
    if err := ctx.Err(); err != nil {
        return nil, err
    }
    e.mu.Lock()
    defer e.mu.Unlock()
    if e.closed {
        return nil, ErrClosed
    }
    ent, ok := e.idx.GetSeq(seq)
    if !ok {
        return nil, ErrNotFound
    }
    return ent, nil
}

// ListEntries 列出序号范围内的条目。
func (e *Engine) ListEntries(from, to uint64, level ReadConsistency) []*Entry {
    e.mu.Lock()
    defer e.mu.Unlock()
    if e.closed {
        return nil
    }
    raw := e.idx.Range(from, to)
    if level == ReadHalf {
        return raw
    }
    out := make([]*Entry, 0, len(raw))
    for _, ent := range raw {
        if ent.Phase == PhaseCommitted {
            out = append(out, ent)
        }
    }
    return out
}
