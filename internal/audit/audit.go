package audit

import (
    "bufio"
    "os"
    "sync"
    "time"
)

type Logger struct {
    mu sync.Mutex
    f  *os.File
    w  *bufio.Writer
}

func Open(path string) (*Logger, error) {
    f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
    if err != nil {
        return nil, err
    }
    return &Logger{f: f, w: bufio.NewWriter(f)}, nil
}

func (l *Logger) Log(kind, ref string) error {
    l.mu.Lock()
    defer l.mu.Unlock()
    if l.f == nil {
        return nil
    }
    _, err := l.w.WriteString(time.Now().UTC().Format(time.RFC3339Nano) + "\t" + kind + "\t" + ref + "\n")
    if err != nil {
        return err
    }
    return l.w.Flush()
}

func (l *Logger) Close() error {
    l.mu.Lock()
    defer l.mu.Unlock()
    if l.f == nil {
        return nil
    }
    _ = l.w.Flush()
    return l.f.Close()
}
