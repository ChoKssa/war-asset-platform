package bootstrap

import (
	"os"
	"strings"

	"github.com/ChoKssa/war-asset/internal/logging"
	"github.com/ethereum/go-ethereum/common"
)

func MustEnv(k string) string {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		logging.LogSystemEvent(logging.LevelFatal, "missing required environment variable: "+k, "env", logging.Fields{
			"variable": k,
		})
		os.Exit(1)
	}
	return v
}

func OptionalEnv(key, def string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		logging.LogSystemEvent(logging.LevelWarn, "using default value for optional environment variable: "+key, "env", logging.Fields{
			"variable": key,
			"default":  def,
		})
		return def
	}
	return v
}

func MustAddr(envKey string) common.Address {
	v := os.Getenv(envKey)
	if v == "" {
		logging.LogSystemEvent(logging.LevelFatal, "missing required environment variable: "+envKey, "env", logging.Fields{
			"variable": envKey,
		})
		os.Exit(1)
	}
	if !common.IsHexAddress(v) {
		logging.LogSystemEvent(logging.LevelFatal, "invalid hex address for environment variable: "+envKey, "env", logging.Fields{
			"variable": envKey,
		})
		os.Exit(1)
	}
	return common.HexToAddress(v)
}

// OptionalAddr returns the address from env key, or the zero address if unset/invalid.
func OptionalAddr(envKey string) common.Address {
	v := strings.TrimSpace(os.Getenv(envKey))
	if v == "" || !common.IsHexAddress(v) {
		return common.Address{}
	}
	return common.HexToAddress(v)
}
