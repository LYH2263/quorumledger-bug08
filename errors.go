package quorumledger

import "errors"

var (
    ErrClosed       = errors.New("quorumledger: closed")
    ErrNotFound     = errors.New("quorumledger: not found")
    ErrInvalid      = errors.New("quorumledger: invalid argument")
    ErrQuorum       = errors.New("quorumledger: quorum not reached")
    ErrReplica      = errors.New("quorumledger: unknown replica")
    ErrStaleBallot  = errors.New("quorumledger: stale ballot")
    ErrDuplicate    = errors.New("quorumledger: duplicate replica")
    ErrSyncGap      = errors.New("quorumledger: sync gap")
    ErrReadLevel    = errors.New("quorumledger: read consistency")
)
