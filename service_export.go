package quorumledger

import (
	"encoding/json"
	"os"
)

// ExportJSON 导出条目 JSON 到 writer。
func (e *Engine) ExportJSON(path string) error {
	e.mu.Lock()
	ents := e.idx.Range(0, 0)
	def := Definition{
		ClusterID:   e.opts.ClusterID,
		ReplicaID:   e.opts.ReplicaID,
		WriteQuorum: e.acks.Needed(),
		ReadQuorum:  EffectiveReadQuorum(e.opts, 1+e.replicas.Count()),
		Replicas:    e.replicas.List(),
		UpdatedAt:   e.opts.Clock.Now(),
	}
	e.mu.Unlock()
	payload := struct {
		Definition Definition `json:"definition"`
		Entries    []*Entry   `json:"entries"`
	}{Definition: def, Entries: ents}
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Health 返回简要健康状态。
type Health struct {
	OK       bool   `json:"ok"`
	Closed   bool   `json:"closed"`
	HeadSeq  uint64 `json:"head_seq"`
	Pending  int    `json:"pending"`
	Replicas int    `json:"replicas"`
}

func (e *Engine) Health() Health {
	e.mu.Lock()
	defer e.mu.Unlock()
	return Health{
		OK:       !e.closed,
		Closed:   e.closed,
		HeadSeq:  e.idx.MaxSeq(),
		Pending:  e.idx.PendingCount(),
		Replicas: e.replicas.Count(),
	}
}
