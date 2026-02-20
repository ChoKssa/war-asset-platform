package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ChoKssa/war-asset/internal/api/router"
	"github.com/ChoKssa/war-asset/internal/bootstrap"
	"github.com/ChoKssa/war-asset/internal/bootstrap/config"
	"github.com/ChoKssa/war-asset/internal/database"
	"github.com/ChoKssa/war-asset/internal/database/repository"
	"github.com/ChoKssa/war-asset/internal/evm"
	"github.com/ChoKssa/war-asset/internal/ipfs"
	"github.com/ChoKssa/war-asset/internal/logging"
	"github.com/ChoKssa/war-asset/internal/notify"
	"github.com/ChoKssa/war-asset/internal/services"
)

func main() {
	// Logger
	logFile, err := bootstrap.InitLogger()
	if err != nil {
		log.Fatalf("logger init failed: %v", err)
	}
	defer func() {
		_ = logFile.Close()
	}()

	cfg, err := config.LoadAPIConfig()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// DB
	db, err := database.NewConnection(cfg.DatabaseURL)
	if err != nil {
		logging.LogSystemEvent(logging.LevelFatal, "Unable to start server", "database", logging.Fields{
			"error": err.Error(),
		})
	}

	// Repo
	repo := repository.New(db)

	evmClient, err := evm.New(cfg.RpcURL, evm.Contracts{
		ComplianceRegistry: cfg.ComplianceRegistry,
		Oracle:             cfg.Oracle,
		WAT:                cfg.WAT,
		USDC:               cfg.USDC,
		MiniatureNFT:       cfg.MiniatureNFT,
		Marketplace:        cfg.Marketplace,
	})
	if err != nil {
		logging.LogSystemEvent(logging.LevelFatal, "Unable to start server", "evm client", logging.Fields{
			"error": err.Error(),
		})
	}

	// Set private key for transactions
	if err := evmClient.SetPrivateKey(cfg.BackendPrivateKey); err != nil {
		logging.LogSystemEvent(logging.LevelFatal, "Unable to start server", "evm private key", logging.Fields{
			"error": err.Error(),
		})
	}

	jwtSecret := []byte(cfg.HTTPSecret)
	jwtTTL := 24 * time.Hour

	// Router
	r := router.New(&services.Services{
		Repo:            repo,
		Evm:             evmClient,
		DeployerAddress: cfg.DeployerAddress,
		Auth: &services.AuthService{
			Mail:            notify.NewMailgun(cfg.MailgunAPIKey, cfg.MailgunDomain, cfg.MailgunFrom),
			Repo:            repo,
			OTPSecret:       []byte(cfg.OTPSecret),
			OTPTTL:          5 * time.Minute,
			OTPMaxTries:     5,
			JWTSecret:       jwtSecret,
			JWTIssuer:       cfg.JWTIssuer,
			JWTTTL:          jwtTTL,
			OTPPurposeLogin: "login",
		},
		Tokenisation: &services.TokenizationService{
			Repo:   repo,
			Pinata: ipfs.NewPinata(cfg.PinataAPIKey, cfg.PinataSecret, cfg.PinataJWT, cfg.PinataGateway),
			EVM:    evmClient,
		},
	})

	srv := &http.Server{
		Addr:              ":" + cfg.APIPort,
		Handler:           r,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logging.LogSystemEvent(logging.LevelInfo, "api listening", "server", logging.Fields{
			"addr": srv.Addr,
		})
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logging.LogSystemEvent(logging.LevelFatal, "api server error", "server", logging.Fields{
				"error": err.Error(),
			})
		}
	}()

	ch := make(chan os.Signal, 2)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	logging.LogSystemEvent(logging.LevelInfo, "shutting down server", "server", nil)

	if err := srv.Shutdown(ctx); err != nil {
		logging.LogSystemEvent(logging.LevelError, "server shutdown error", "server", logging.Fields{
			"error": err.Error(),
		})
	}
}
