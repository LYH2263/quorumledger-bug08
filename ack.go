package quorumledger

import "sync"

// ackTracker 记录各副本对某 seq 的确认。
type ackTracker struct {
    mu      sync.Mutex
    needed  int
    voters  map[string]map[uint64]struct{}
    counts  map[uint64]int
}

func newAckTracker(needed int) *ackTracker {
    return &ackTracker{
        needed: needed,
        voters: make(map[string]map[uint64]struct{}),
        counts: make(map[uint64]int),
    }
}

func (a *ackTracker) SetNeeded(n int) {
    a.mu.Lock()
    defer a.mu.Unlock()
    if n > 0 {
        a.needed = n
    }
}

func (a *ackTracker) Needed() int {
    a.mu.Lock()
    defer a.mu.Unlock()
    return a.needed
}

func (a *ackTracker) Ack(replicaID string, seq uint64) (int, bool) {
    a.mu.Lock()
    defer a.mu.Unlock()
    if replicaID == "" {
        return a.counts[seq], false
    }
    if _, ok := a.voters[replicaID]; !ok {
        a.voters[replicaID] = make(map[uint64]struct{})
    }
    if _, dup := a.voters[replicaID][seq]; dup {
        return a.counts[seq], HasWriteQuorum(a.counts[seq], a.needed)
    }
    a.voters[replicaID][seq] = struct{}{}
    a.counts[seq]++
    return a.counts[seq], HasWriteQuorum(a.counts[seq], a.needed)
}

func (a *ackTracker) Count(seq uint64) int {
    a.mu.Lock()
    defer a.mu.Unlock()
    return a.counts[seq]
}

func (a *ackTracker) Clear(seq uint64) {
    a.mu.Lock()
    defer a.mu.Unlock()
    delete(a.counts, seq)
    for rid := range a.voters {
        delete(a.voters[rid], seq)
    }
}
