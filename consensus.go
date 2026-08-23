package quorumledger

import "fmt"

// ConsensusState 汇总当前共识视图。
type ConsensusState struct {
    Ballot      uint64 `json:"ballot"`
    WriteQuorum int    `json:"write_quorum"`
    ReadQuorum  int    `json:"read_quorum"`
    ReplicaCount int   `json:"replica_count"`
    HeadSeq     uint64 `json:"head_seq"`
    Pending     int    `json:"pending"`
}

func (e *Engine) ConsensusState() ConsensusState {
    e.mu.Lock()
    defer e.mu.Unlock()
    total := 1 + e.replicas.Count()
    return ConsensusState{
        Ballot:       e.ballot.Current(),
        WriteQuorum:  e.acks.Needed(),
        ReadQuorum:   EffectiveReadQuorum(e.opts, total),
        ReplicaCount: total,
        HeadSeq:      e.idx.MaxSeq(),
        Pending:      e.idx.PendingCount(),
    }
}

// ValidateAck 检查确认是否满足选票与序号约束。
func ValidateAck(ent *Entry, replicaID string, ballot uint64) error {
    if ent == nil {
        return ErrNotFound
    }
    if replicaID == "" {
        return fmt.Errorf("%w: replica", ErrInvalid)
    }
    if ent.Ballot != ballot {
        return ErrStaleBallot
    }
    if ent.Phase == PhaseCommitted {
        return nil
    }
    return nil
}

// QuorumProgress 返回某 seq 的确认进度。
type QuorumProgress struct {
    Seq     uint64 `json:"seq"`
    Acks    int    `json:"acks"`
    Needed  int    `json:"needed"`
    Phase   Phase  `json:"phase"`
    Missing int    `json:"missing"`
}

func (e *Engine) QuorumProgress(seq uint64) (QuorumProgress, error) {
    e.mu.Lock()
    defer e.mu.Unlock()
    ent, ok := e.idx.GetSeq(seq)
    if !ok {
        return QuorumProgress{}, ErrNotFound
    }
    acks := e.acks.Count(seq)
    needed := ent.Needed
    missing := needed - acks
    if missing < 0 {
        missing = 0
    }
    return QuorumProgress{
        Seq: seq, Acks: acks, Needed: needed, Phase: ent.Phase, Missing: missing,
    }, nil
}

// ListQuorumProgress 列出所有 pending 条目的确认进度。
func (e *Engine) ListQuorumProgress() []QuorumProgress {
    e.mu.Lock()
    defer e.mu.Unlock()
    out := make([]QuorumProgress, 0)
    for _, seq := range e.idx.order {
        ent := e.idx.bySeq[seq]
        if ent.Phase != PhasePending {
            continue
        }
        acks := e.acks.Count(seq)
        missing := ent.Needed - acks
        if missing < 0 {
            missing = 0
        }
        out = append(out, QuorumProgress{
            Seq: seq, Acks: acks, Needed: ent.Needed, Phase: ent.Phase, Missing: missing,
        })
    }
    return out
}

// RecalculateQuorum 在副本变化后重算并返回新法定人数。
func (e *Engine) RecalculateQuorum() int {
    e.mu.Lock()
    defer e.mu.Unlock()
    e.recalcQuorum()
    return e.acks.Needed()
}
