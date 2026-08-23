package quorumledger

import (
    "context"
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
)

// WALRecord 预写日志记录。
type WALRecord struct {
    Op      string `json:"op"`
    Seq     uint64 `json:"seq"`
    Key     string `json:"key"`
    Payload []byte `json:"payload"`
}

// AppendWAL 将操作追加到预写日志文件（管理/恢复用）。
func AppendWAL(path string, rec WALRecord) error {
    if path == "" {
        return fmt.Errorf("%w: wal path", ErrInvalid)
    }
    if d := filepath.Dir(path); d != "." {
        if err := os.MkdirAll(d, 0o755); err != nil {
            return err
        }
    }
    f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
    if err != nil {
        return err
    }
    defer f.Close()
    b, err := json.Marshal(rec)
    if err != nil {
        return err
    }
    if _, err := f.Write(append(b, '\n')); err != nil {
        return err
    }
    return nil
}

// ReplayWAL 顺序重放预写日志到引擎。
func ReplayWAL(path string, eng *Engine) (int, error) {
    b, err := os.ReadFile(path)
    if err != nil {
        return 0, err
    }
    n := 0
    for _, line := range splitLines(b) {
        if len(line) == 0 {
            continue
        }
        var rec WALRecord
        if err := json.Unmarshal(line, &rec); err != nil {
            return n, err
        }
        switch rec.Op {
        case "append":
            if _, err := eng.Append(nil, rec.Key, rec.Payload); err != nil {
                return n, err
            }
            n++
        default:
            return n, fmt.Errorf("%w: op %s", ErrInvalid, rec.Op)
        }
    }
    return n, nil
}

func splitLines(b []byte) [][]byte {
    out := make([][]byte, 0)
    start := 0
    for i := 0; i < len(b); i++ {
        if b[i] != '\n' {
            continue
        }
        out = append(out, b[start:i])
        start = i + 1
    }
    if start < len(b) {
        out = append(out, b[start:])
    }
    return out
}

func (e *Engine) AppendWithWAL(ctx context.Context, walPath, key string, value []byte) (*WriteResult, error) {
    res, err := e.Append(ctx, key, value)
    if err != nil {
        return nil, err
    }
    _ = AppendWAL(walPath, WALRecord{Op: "append", Seq: res.Seq, Key: key, Payload: value})
    return res, nil
}
