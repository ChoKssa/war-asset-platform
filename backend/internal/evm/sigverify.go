package evm

import (
	"encoding/hex"
	"strings"

	"github.com/ChoKssa/war-asset/internal/xerrors"
	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func NormalizeAddress(addr string) (common.Address, error) {
	if !common.IsHexAddress(addr) {
		return common.Address{}, xerrors.New(xerrors.InvalidInput, "invalid address format")
	}
	return common.HexToAddress(strings.ToLower(addr)), nil
}

func VerifyPersonalSign(address string, message string, signatureHex string) (bool, error) {
	want, err := NormalizeAddress(address)
	if err != nil {
		return false, err
	}

	sig, err := decodeSig(signatureHex)
	if err != nil {
		return false, err
	}

	hash := accounts.TextHash([]byte(message))

	pub, err := crypto.SigToPub(hash, sig)
	if err != nil {
		return false, xerrors.New(xerrors.InvalidInput, "bad signature")
	}

	got := crypto.PubkeyToAddress(*pub)

	return strings.EqualFold(got.Hex(), want.Hex()), nil
}

func decodeSig(signatureHex string) ([]byte, error) {
	s := strings.TrimPrefix(signatureHex, "0x")
	b, err := hex.DecodeString(s)
	if err != nil {
		return nil, xerrors.New(xerrors.InvalidInput, "bad signature")
	}
	if len(b) != 65 {
		return nil, xerrors.New(xerrors.InvalidInput, "bad signature")
	}
	if b[64] == 27 || b[64] == 28 {
		b[64] -= 27
	}
	if b[64] != 0 && b[64] != 1 {
		return nil, xerrors.New(xerrors.InvalidInput, "invalid signature: V must be 0 or 1")
	}
	return b, nil
}
