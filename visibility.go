package quorumledger

import "sort"

// VisibilityPolicy 控制不同角色能看到哪些阶段。
type VisibilityPolicy struct {
    AllowHalfRead bool
    HidePendingOlderThan int
}

func DefaultVisibility(allowHalf bool) VisibilityPolicy {
    return VisibilityPolicy{AllowHalfRead: allowHalf, HidePendingOlderThan: 0}
}

func (p VisibilityPolicy) CanRead(ent *Entry, level ReadConsistency) bool {
    if ent == nil {
        return false
    }
    if level == ReadHalf && !p.AllowHalfRead {
        return false
    }
    return EntryVisible(ent, level)
}

// FilterVisible 按一致性过滤条目切片。
func FilterVisible(entries []*Entry, level ReadConsistency, pol VisibilityPolicy) []*Entry {
    out := make([]*Entry, 0, len(entries))
    for _, ent := range entries {
        if pol.CanRead(ent, level) {
            out = append(out, ent)
        }
    }
    return out
}

// LatestVisiblePerKey 返回每个键在指定一致性下最新可见条目。
func LatestVisiblePerKey(entries []*Entry, level ReadConsistency) map[string]*Entry {
    latest := make(map[string]*Entry)
    order := append([]*Entry(nil), entries...)
    sort.Slice(order, func(i, j int) bool { return order[i].Seq < order[j].Seq })
    for _, ent := range order {
        if !EntryVisible(ent, level) {
            continue
        }
        latest[ent.Key] = ent
    }
    return latest
}

// PendingKeys 列出仍处于半提交的键。
func PendingKeys(entries []*Entry) []string {
    seen := make(map[string]struct{})
    out := make([]string, 0)
    for _, ent := range entries {
        if ent.Phase != PhasePending {
            continue
        }
        if _, ok := seen[ent.Key]; ok {
            continue
        }
        seen[ent.Key] = struct{}{}
        out = append(out, ent.Key)
    }
    sort.Strings(out)
    return out
}

// VisibilityReport 半提交可见性报告。
type VisibilityReport struct {
    PendingKeys []string `json:"pending_keys"`
    HalfAllowed bool     `json:"half_allowed"`
    Total       int      `json:"total"`
    VisibleHalf int      `json:"visible_half"`
    VisibleCommitted int `json:"visible_committed"`
}

func BuildVisibilityReport(entries []*Entry, pol VisibilityPolicy) VisibilityReport {
    rep := VisibilityReport{
        PendingKeys: PendingKeys(entries),
        HalfAllowed: pol.AllowHalfRead,
        Total:       len(entries),
    }
    for _, ent := range entries {
        if EntryVisible(ent, ReadHalf) {
            rep.VisibleHalf++
        }
        if EntryVisible(ent, ReadCommitted) {
            rep.VisibleCommitted++
        }
    }
    return rep
}

func (e *Engine) VisibilityReport() VisibilityReport {
    e.mu.Lock()
    defer e.mu.Unlock()
    ents := e.idx.Range(0, 0)
    pol := DefaultVisibility(e.opts.AllowHalfRead)
    return BuildVisibilityReport(ents, pol)
}

// ObserveKey 返回某键在两种一致性下的可见值对比。
type KeyObservation struct {
    Key              string `json:"key"`
    CommittedFound   bool   `json:"committed_found"`
    HalfFound        bool   `json:"half_found"`
    CommittedSeq     uint64 `json:"committed_seq"`
    HalfSeq          uint64 `json:"half_seq"`
}

func (e *Engine) ObserveKey(key string) KeyObservation {
    e.mu.Lock()
    defer e.mu.Unlock()
    obs := KeyObservation{Key: key}
    if ent, ok := e.idx.LatestKey(key, PhaseCommitted); ok {
        obs.CommittedFound = true
        obs.CommittedSeq = ent.Seq
    }
    if ent, ok := e.idx.LatestKey(key, PhasePending); ok {
        obs.HalfFound = true
        obs.HalfSeq = ent.Seq
    }
    return obs
}
