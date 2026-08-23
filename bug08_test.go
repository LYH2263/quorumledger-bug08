package quorumledger_test

import (
	"context"
	"testing"

	quorumledger "github.com/LYH2263/go-quorumledger"
)

func TestBug08_CommittedReadSkipsPending(t *testing.T) {
	eng2 := newTestEngine(t, quorumledger.Options{WriteQuorum: 2})
	ctx := context.Background()
	mustRegister(t, eng2, "r1")
	mustRegister(t, eng2, "r2")
	mustAppendAcked(t, eng2, "vis/k", []byte("committed"), []string{"r1", "r2"})
	pending, err := eng2.Append(ctx, "vis/k", []byte("pending"))
	if err != nil {
		t.Fatal(err)
	}
	if pending.Phase == quorumledger.PhaseCommitted {
		t.Fatal("want pending second write")
	}
	read, err := eng2.Read(ctx, "vis/k", quorumledger.ReadCommitted)
	if err != nil {
		t.Fatal(err)
	}
	if !read.Found || string(read.Value) != "committed" {
		t.Fatalf("committed read got %q phase=%s", read.Value, read.Phase)
	}
}
