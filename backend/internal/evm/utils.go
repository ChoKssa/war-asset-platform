package evm

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

func TopicUint256(t common.Hash) *big.Int {
	return new(big.Int).SetBytes(t.Bytes())
}

func TopicAddress(t common.Hash) common.Address {
	// last 20 bytes
	return common.BytesToAddress(t.Bytes()[12:])
}
