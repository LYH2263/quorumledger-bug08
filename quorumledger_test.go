package quorumledger_test

import (
	"context"
	"testing"

	quorumledger "github.com/LYH2263/go-quorumledger"
)

func newTestEngine(t *testing.T, opts quorumledger.Options) *quorumledger.Engine {
	t.Helper()
	eng, err := quorumledger.New(opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = eng.Close() })
	return eng
}

func mustRegister(t *testing.T, eng *quorumledger.Engine, id string) {
	t.Helper()
	if err := eng.RegisterReplica(quorumledger.ReplicaInfo{ID: id, Addr: "http://" + id}); err != nil {
		t.Fatal(err)
	}
}

func mustAppend(t *testing.T, eng *quorumledger.Engine, key string, value []byte) *quorumledger.WriteResult {
	t.Helper()
	res, err := eng.Append(context.Background(), key, value)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func mustAppendAcked(t *testing.T, eng *quorumledger.Engine, key string, value []byte, peers []string) *quorumledger.WriteResult {
	t.Helper()
	res, err := eng.AppendWithReplicaAcks(context.Background(), key, value, peers)
	if err != nil {
		t.Fatal(err)
	}
	return res
}
