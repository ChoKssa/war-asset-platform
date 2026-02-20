package database

import (
	"fmt"

	"github.com/ChoKssa/war-asset/internal/database/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewConnection opens a DB connection WITHOUT running migrations.
func NewConnection(url string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, err
	}
	return db, nil
}

// Migrate applies schema changes for all models.
func Migrate(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("db is nil")
	}

	// User models
	if err := db.AutoMigrate(
		&models.User{},
		&models.AuthOTP{},
	); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	// Wallet models
	if err := db.AutoMigrate(
		&models.UserWallet{},
		&models.WalletLinkChallenge{},
	); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	// Tokenization models
	if err := db.AutoMigrate(
		&models.TokenizationRequest{},
		&models.TokenizationImage{},
	); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	// Blockchain models
	if err := db.AutoMigrate(
		&models.IndexerCursor{},
		&models.AuditLog{},
		&models.OracleSnapshot{},
		&models.TokenTransfer{},
		&models.WatBalance{},
		&models.NFTOwnership{},
		&models.MarketplaceListing{},
		&models.MarketplaceEvent{},
	); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	return nil
}
