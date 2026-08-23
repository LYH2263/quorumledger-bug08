package quorumledger

import "time"

// Phase 记账条目的提交阶段。
type Phase string

const (
    PhasePending   Phase = "pending"
    PhaseCommitted Phase = "committed"
)

// ReadConsistency 读取时是否包含半提交条目。
type ReadConsistency string

const (
    ReadCommitted ReadConsistency = "committed"
    ReadHalf      ReadConsistency = "half"
)

// Entry 账本中的一条记录。
type Entry struct {
    Seq       uint64
    Key       string
    Value     []byte
    Phase     Phase
    Ballot    uint64
    Acks      int
    Needed    int
    Writer    string
    CreatedAt time.Time
    CommitAt  time.Time
}

// ReplicaInfo 已注册副本的元数据。
type ReplicaInfo struct {
    ID         string
    Addr       string
    LastSeq    uint64
    LastSeen   time.Time
    Healthy    bool
    LagEntries int
}

// WriteResult 单次写入结果。
type WriteResult struct {
    Seq      uint64
    Phase    Phase
    Acks     int
    Needed   int
    Committed bool
}

// ReadResult 读取结果。
type ReadResult struct {
    Key       string
    Value     []byte
    Seq       uint64
    Phase     Phase
    Found     bool
    Consistency ReadConsistency
}

// SyncReport 副本同步摘要。
type SyncReport struct {
    PeerID     string
    FromSeq    uint64
    ToSeq      uint64
    Pulled     int
    Pushed     int
    LagBefore  int
    LagAfter   int
}

// Stats 引擎运行统计。
type Stats struct {
    Entries      int
    Pending      int
    Committed    int
    Replicas     int
    WritesOK     int64
    WritesWait   int64
    ReadsOK      int64
    SyncRuns     int64
    LastSeq      uint64
    QuorumWrite  int
    QuorumRead   int
}

// Definition 可持久化的集群定义快照。
type Definition struct {
    ClusterID   string
    ReplicaID   string
    WriteQuorum int
    ReadQuorum  int
    Replicas    []ReplicaInfo
    UpdatedAt   time.Time
}
