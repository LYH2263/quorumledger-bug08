package quorumledger

// QuorumSize 根据副本总数计算法定人数（多数派）。
func QuorumSize(replicaCount int) int {
    if replicaCount <= 0 {
        return 1
    }
    return replicaCount/2 + 1
}

// EffectiveWriteQuorum 返回写入所需确认数。
func EffectiveWriteQuorum(opts Options, replicaCount int) int {
    q := QuorumSize(replicaCount)
    if opts.WriteQuorum > q {
        return opts.WriteQuorum
    }
    if opts.WriteQuorum > 0 {
        return opts.WriteQuorum
    }
    return q
}

// EffectiveReadQuorum 返回读取所需副本参与数。
func EffectiveReadQuorum(opts Options, replicaCount int) int {
    if opts.ReadQuorum > 0 {
        return opts.ReadQuorum
    }
    return 1
}

// HasWriteQuorum 判断确认数是否达到写入法定人数。
func HasWriteQuorum(acks, needed int) bool {
    return acks >= needed && needed > 0
}

// VisiblePhase 根据读一致性决定可见阶段。
func VisiblePhase(level ReadConsistency) Phase {
    if level == ReadHalf {
        return PhasePending
    }
    return PhaseCommitted
}

// EntryVisible 判断条目对给定一致性是否可见。
func EntryVisible(e *Entry, level ReadConsistency) bool {
    if e == nil {
        return false
    }
    if level == ReadHalf {
        return e.Phase == PhasePending || e.Phase == PhaseCommitted
    }
    return e.Phase == PhaseCommitted
}
