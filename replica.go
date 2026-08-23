package quorumledger

import (
    "fmt"
    "sort"
    "time"
)

// replicaRegistry 管理已知副本与其滞后信息。
type replicaRegistry struct {
    localID string
    peers   map[string]*ReplicaInfo
}

func newReplicaRegistry(localID string) *replicaRegistry {
    return &replicaRegistry{
        localID: localID,
        peers:   make(map[string]*ReplicaInfo),
    }
}

func (r *replicaRegistry) Register(info ReplicaInfo) error {
    if info.ID == "" {
        return fmt.Errorf("%w: empty replica id", ErrInvalid)
    }
    if info.ID == r.localID {
        return fmt.Errorf("%w: cannot register self", ErrInvalid)
    }
    if _, ok := r.peers[info.ID]; ok {
        return fmt.Errorf("%w: %s", ErrDuplicate, info.ID)
    }
    cp := info
    cp.LastSeen = time.Now()
    r.peers[info.ID] = &cp
    return nil
}

func (r *replicaRegistry) Touch(id string, lastSeq uint64, healthy bool) error {
    p, ok := r.peers[id]
    if !ok {
        return fmt.Errorf("%w: %s", ErrReplica, id)
    }
    p.LastSeq = lastSeq
    p.LastSeen = time.Now()
    p.Healthy = healthy
    return nil
}

func (r *replicaRegistry) List() []ReplicaInfo {
    out := make([]ReplicaInfo, 0, len(r.peers))
    for _, p := range r.peers {
        out = append(out, *p)
    }
    sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
    return out
}

func (r *replicaRegistry) Count() int { return len(r.peers) }

func (r *replicaRegistry) Get(id string) (ReplicaInfo, bool) {
    p, ok := r.peers[id]
    if !ok {
        return ReplicaInfo{}, false
    }
    return *p, true
}

func (r *replicaRegistry) UpdateLag(headSeq uint64) {
    for _, p := range r.peers {
        if headSeq >= p.LastSeq {
            p.LagEntries = int(headSeq - p.LastSeq)
        } else {
            p.LagEntries = 0
        }
    }
}
