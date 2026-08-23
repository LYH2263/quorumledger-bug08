package store

import (
    "encoding/json"
    "os"
    "path/filepath"
    "time"
)

// EntryRecord 持久化用的条目快照（避免与根包循环依赖）。
type EntryRecord struct {
    Seq       uint64    `json:"seq"`
    Key       string    `json:"key"`
    Value     []byte    `json:"value"`
    Phase     string    `json:"phase"`
    Ballot    uint64    `json:"ballot"`
    Acks      int       `json:"acks"`
    Needed    int       `json:"needed"`
    Writer    string    `json:"writer"`
    CreatedAt time.Time `json:"created_at"`
    CommitAt  time.Time `json:"commit_at"`
}

// Snapshot 可序列化的账本快照。
type Snapshot struct {
    ClusterID string        `json:"cluster_id"`
    ReplicaID string        `json:"replica_id"`
    NextSeq   uint64        `json:"next_seq"`
    Entries   []EntryRecord `json:"entries"`
}

// Store 持久化接口。
type Store interface {
    PutEntry(EntryRecord) error
    Close() error
}

type dirStore struct {
    root string
}

func OpenDir(root string) (Store, error) {
    if err := os.MkdirAll(root, 0o755); err != nil {
        return nil, err
    }
    return &dirStore{root: root}, nil
}

func (d *dirStore) PutEntry(e EntryRecord) error {
    if e.Seq == 0 || e.Phase != "committed" {
        return nil
    }
    b, err := json.Marshal(e)
    if err != nil {
        return err
    }
    name := filepath.Join(d.root, "entry-"+formatSeq(e.Seq)+".json")
    tmp := name + ".tmp"
    if err := os.WriteFile(tmp, b, 0o644); err != nil {
        return err
    }
    return os.Rename(tmp, name)
}

func (d *dirStore) Close() error { return nil }

func formatSeq(n uint64) string {
    const digits = "0123456789"
    if n == 0 {
        return "0"
    }
    var buf [20]byte
    i := len(buf)
    for n > 0 {
        i--
        buf[i] = digits[n%10]
        n /= 10
    }
    return string(buf[i:])
}

func SaveSnapshot(path string, snap Snapshot) error {
    if d := filepath.Dir(path); d != "." {
        if err := os.MkdirAll(d, 0o755); err != nil {
            return err
        }
    }
    b, err := json.MarshalIndent(snap, "", "  ")
    if err != nil {
        return err
    }
    tmp := path + ".tmp"
    if err := os.WriteFile(tmp, b, 0o644); err != nil {
        return err
    }
    return os.Rename(tmp, path)
}

func LoadSnapshot(path string) (Snapshot, error) {
    var snap Snapshot
    b, err := os.ReadFile(path)
    if err != nil {
        return snap, err
    }
    if err := json.Unmarshal(b, &snap); err != nil {
        return snap, err
    }
    return snap, nil
}
