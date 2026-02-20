package evm

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type ParsedTransfer struct {
	BlockNumber uint64
	TxHash      common.Hash
	LogIndex    uint
	Contract    common.Address

	From common.Address
	To   common.Address

	// ERC20: amount (uint256) from data
	// ERC721: tokenId (uint256) from topics[3]
	ValueOrID *big.Int
}

func ParseTransferLog(l types.Log) (ParsedTransfer, bool) {
	// - ERC20: topics length == 3, data length == 32
	// - ERC721: topics length == 4, data length == 0
	if len(l.Topics) < 3 || l.Topics[0] != transferTopic {
		return ParsedTransfer{}, false
	}

	from := TopicAddress(l.Topics[1])
	to := TopicAddress(l.Topics[2])

	var v *big.Int

	if len(l.Topics) >= 4 {
		// ERC721: tokenId in topic[3] (uint256, left-padded to 32 bytes)
		v = TopicUint256(l.Topics[3])
	} else {
		// ERC20: amount in data (32 bytes uint256)
		if len(l.Data) < 32 {
			return ParsedTransfer{}, false
		}
		v = new(big.Int).SetBytes(l.Data[:32])
	}

	return ParsedTransfer{
		BlockNumber: l.BlockNumber,
		TxHash:      l.TxHash,
		LogIndex:    l.Index,
		Contract:    l.Address,
		From:        from,
		To:          to,
		ValueOrID:   v,
	}, true
}
