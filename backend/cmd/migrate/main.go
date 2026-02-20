package main

import (
	"os"

	"github.com/ChoKssa/war-asset/internal/bootstrap"
	"github.com/ChoKssa/war-asset/internal/database"
	"github.com/ChoKssa/war-asset/internal/logging"
)

func main() {
	logFile, err := bootstrap.InitLogger()
	if err != nil {
		panic(err)
	}
	defer func() { _ = logFile.Close() }()

	db, err := database.NewConnection(bootstrap.MustEnv("DATABASE_URL"))
	if err != nil {
		logging.LogSystemEvent(logging.LevelFatal, "failed to connect database", "cmd.migrate", logging.Fields{
			"error": err.Error(),
		})
		os.Exit(1)
	}

	if err := database.Migrate(db); err != nil {
		logging.LogSystemEvent(logging.LevelFatal, "failed to migrate database", "cmd.migrate", logging.Fields{
			"error": err.Error(),
		})
		os.Exit(1)
	}

	logging.LogSystemEvent(logging.LevelInfo, "migrations applied successfully", "cmd.migrate", nil)
}
