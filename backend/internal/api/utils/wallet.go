package utils

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/ChoKssa/war-asset/internal/xerrors"
)

func RandomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", xerrors.Wrap(xerrors.ServerErr, "failed to generate random bytes", err)
	}
	return hex.EncodeToString(b), nil
}

func BuildWalletLinkMessage(app string, chainID uint64, address string, nonce string, expiresAt time.Time) string {
	return app + " wallet link\n" +
		"ChainID: " + StrconvFormatUint(chainID) + "\n" +
		"Address: " + address + "\n" +
		"Nonce: " + nonce + "\n" +
		"ExpiresAt: " + expiresAt.Format(time.RFC3339)
}
