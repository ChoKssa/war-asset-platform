package logging

import (
	"io"
	"os"
	"time"

	log "github.com/sirupsen/logrus"
)

type InitOptions struct {
	LogDir          string
	TimestampFormat string
	Stdout          bool
}

func InitLogger(opts InitOptions) (*os.File, error) {
	logPath := opts.LogDir
	if logPath == "" {
		logPath = "logs"
	}

	if opts.TimestampFormat == "" {
		opts.TimestampFormat = time.RFC3339
	}

	if err := EnsureDir(logPath); err != nil {
		return nil, err
	}

	file, err := DailyLogFile(logPath)
	if err != nil {
		return nil, err
	}

	log.SetFormatter(&log.JSONFormatter{
		TimestampFormat: opts.TimestampFormat,
	})

	var out io.Writer = file
	if opts.Stdout {
		out = io.MultiWriter(file, os.Stdout)
	}
	log.SetOutput(out)

	return file, nil
}
