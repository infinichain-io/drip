// Package zeroex wraps the 0x Swap API (Permit2).
// Docs: https://0x.org/docs/api
package zeroex

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type Client struct {
	apiKey  string
	baseURL string
}

func New(apiKey string) *Client {
	return &Client{apiKey: apiKey, baseURL: "https://api.0x.org"}
}

type QuoteReq struct {
	ChainID          uint64
	SellToken        common.Address
	BuyToken         common.Address
	SellAmount       *big.Int
	Taker            common.Address
	SlippageBps      uint
	SwapFeeRecipient common.Address
	SwapFeeBps       uint
	SwapFeeToken     common.Address
}

type Quote struct {
	BuyAmount   *big.Int
	SellAmount  *big.Int
	Transaction Transaction
	Permit2     *Permit2
}

type Transaction struct {
	To    common.Address
	Data  []byte
	Value *big.Int
	Gas   uint64
}

type Permit2 struct {
	EIP712 []byte
}

func (c *Client) Quote(ctx context.Context, req QuoteReq) (*Quote, error) {
	// TODO: implement GET /swap/permit2/quote with api key header
	return nil, errNotImplemented
}

var errNotImplemented = errNotImpl{}

type errNotImpl struct{}

func (errNotImpl) Error() string { return "0x client not implemented yet" }
