package bootstrap

import (
	"os"
	"time"

	"github.com/ChoKssa/war-asset/internal/logging"
)

func InitLogger() (*os.File, error) {
	return logging.InitLogger(logging.InitOptions{
		LogDir:          "logs",
		TimestampFormat: time.RFC3339,
		Stdout:          true,
	})
}
