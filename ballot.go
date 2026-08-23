package quorumledger

import "sync"

// BallotBox 维护单调递增的选票代际，用于拒绝乱序确认。
type BallotBox struct {
    mu     sync.Mutex
    current uint64
}

func NewBallotBox() *BallotBox {
    return &BallotBox{current: 1}
}

func (b *BallotBox) Current() uint64 {
    b.mu.Lock()
    defer b.mu.Unlock()
    return b.current
}

func (b *BallotBox) Next() uint64 {
    b.mu.Lock()
    defer b.mu.Unlock()
    b.current++
    return b.current
}

func (b *BallotBox) Accept(ballot uint64) bool {
    b.mu.Lock()
    defer b.mu.Unlock()
    return ballot >= b.current
}

func (b *BallotBox) Bump(min uint64) {
    b.mu.Lock()
    defer b.mu.Unlock()
    if min > b.current {
        b.current = min
    }
}
