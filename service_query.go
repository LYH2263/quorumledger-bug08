package quorumledger

// ListReplicas 返回副本列表。
func (e *Engine) ListReplicas() []ReplicaInfo {
    e.mu.Lock()
    defer e.mu.Unlock()
    return e.replicas.List()
}

// HeadSeq 当前最大序号。
func (e *Engine) HeadSeq() uint64 {
    e.mu.Lock()
    defer e.mu.Unlock()
    return e.idx.MaxSeq()
}

// EntryCount 条目总数。
func (e *Engine) EntryCount() int {
    e.mu.Lock()
    defer e.mu.Unlock()
    return e.idx.Count()
}

// Recent 返回最近 n 条（含半提交）。
func (e *Engine) Recent(n int) []*Entry {
    e.mu.Lock()
    defer e.mu.Unlock()
    if n <= 0 {
        n = 10
    }
    order := e.idx.order
    start := 0
    if len(order) > n {
        start = len(order) - n
    }
    out := make([]*Entry, 0, len(order)-start)
    for _, seq := range order[start:] {
        out = append(out, cloneEntry(e.idx.bySeq[seq]))
    }
    return out
}
