package dca

import (
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

type Status string

const (
	StatusActive Status = "active"
	StatusPaused Status = "paused"
	StatusDone   Status = "done"
	StatusFailed Status = "failed"
)

type Job struct {
	ID          string
	ChainID     uint64
	TokenIn     common.Address
	TokenOut    common.Address
	AmountIn    *big.Int
	Interval    time.Duration
	SlippageBps uint
	MaxRuns     uint
	RunsDone    uint
	NextRunAt   time.Time
	WalletAddr  common.Address
	Status      Status
	CreatedAt   time.Time
}

type Execution struct {
	JobID     string
	TxHash    common.Hash
	AmountIn  *big.Int
	AmountOut *big.Int
	FeeTaken  *big.Int
	GasUsed   uint64
	Status    string
	RanAt     time.Time
}
