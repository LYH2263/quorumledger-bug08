package quorumledger

// Close 关闭引擎并刷盘。
func (e *Engine) Close() error {
    e.mu.Lock()
    defer e.mu.Unlock()
    if e.closed {
        return nil
    }
    e.closed = true
    if e.audit != nil {
        _ = e.audit.Close()
    }
    if e.disk != nil {
        return e.disk.Close()
    }
    return nil
}

// Closed 报告是否已关闭。
func (e *Engine) Closed() bool {
    e.mu.Lock()
    defer e.mu.Unlock()
    return e.closed
}

// Options 返回生效配置副本。
func (e *Engine) Options() Options {
    e.mu.Lock()
    defer e.mu.Unlock()
    return e.opts
}

// SetAllowHalfRead 运行时切换半提交读。
func (e *Engine) SetAllowHalfRead(v bool) {
    e.mu.Lock()
    defer e.mu.Unlock()
    e.opts.AllowHalfRead = v
}
