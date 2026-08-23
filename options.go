package quorumledger

import (
    "github.com/LYH2263/go-quorumledger/internal/clock"
)

// Options 引擎配置。
type Options struct {
    ClusterID    string
    ReplicaID    string
    DataDir      string
    AuditPath    string
    Clock        clock.Clock
    WriteQuorum  int
    ReadQuorum   int
    MaxEntries   int
    SyncBatch    int
    AllowHalfRead bool
}

func (o Options) withDefaults() Options {
    if o.ClusterID == "" {
        o.ClusterID = "default"
    }
    if o.ReplicaID == "" {
        o.ReplicaID = "local"
    }
    if o.Clock == nil {
        o.Clock = clock.System{}
    }
    if o.WriteQuorum <= 0 {
        o.WriteQuorum = 2
    }
    if o.ReadQuorum <= 0 {
        o.ReadQuorum = 1
    }
    if o.MaxEntries <= 0 {
        o.MaxEntries = 10000
    }
    if o.SyncBatch <= 0 {
        o.SyncBatch = 128
    }
    return o
}
