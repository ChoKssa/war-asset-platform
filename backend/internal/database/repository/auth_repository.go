package repository

import (
	"context"
	"errors"
	"time"

	"github.com/ChoKssa/war-asset/internal/database/models"
	"github.com/ChoKssa/war-asset/internal/xerrors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *Repository) GetOrCreateUserByEmail(ctx context.Context, email, firstName, lastName string) (*models.User, error) {
	var u models.User
	err := r.WithTransaction(func(tx *gorm.DB) error {
		err := tx.WithContext(ctx).Where("email = ?", email).First(&u).Error
		if err == nil {
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return xerrors.Wrap(xerrors.ServerErr, "failed to get user", err)
		}

		now := time.Now().UTC()
		u = models.User{
			Email:     email,
			FirstName: firstName,
			LastName:  lastName,
			CreatedAt: now,
			UpdatedAt: now,
		}
		res := tx.WithContext(ctx).Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "email"}},
			DoNothing: true,
		}).Create(&u)
		if res.Error != nil {
			return xerrors.Wrap(xerrors.ServerErr, "failed to create user", res.Error)
		}
		if res.RowsAffected == 0 {
			if err := tx.WithContext(ctx).Where("email = ?", email).First(&u).Error; err != nil {
				return xerrors.Wrap(xerrors.ServerErr, "failed to load existing user", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) InsertOTP(ctx context.Context, otp *models.AuthOTP) error {
	return r.WithTransaction(func(tx *gorm.DB) error {
		if err := tx.WithContext(ctx).Create(otp).Error; err != nil {
			return xerrors.Wrap(xerrors.ServerErr, "failed to insert otp", err)
		}
		return nil
	})
}

func (r *Repository) GetLatestValidOTP(ctx context.Context, email, purpose string, now time.Time) (*models.AuthOTP, error) {
	var o models.AuthOTP
	err := r.DB.WithContext(ctx).
		Where("email = ? AND purpose = ? AND used_at IS NULL AND expires_at > ?", email, purpose, now).
		Order("created_at DESC").
		First(&o).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, xerrors.New(xerrors.NotFound, "no valid otp found")
	}
	if err != nil {
		return nil, xerrors.Wrap(xerrors.ServerErr, "failed to get latest valid otp", err)
	}
	return &o, nil
}

func (r *Repository) MarkOTPUsed(ctx context.Context, id uint, usedAt time.Time) error {
	return r.WithTransaction(func(tx *gorm.DB) error {
		res := tx.WithContext(ctx).
			Model(&models.AuthOTP{}).
			Where("id = ? AND used_at IS NULL", id).
			Updates(map[string]any{"used_at": usedAt})
		if res.Error != nil {
			return xerrors.Wrap(xerrors.ServerErr, "failed to mark otp used", res.Error)
		}
		if res.RowsAffected == 0 {
			return xerrors.New(xerrors.Conflict, "otp already used")
		}
		return nil
	})
}

func (r *Repository) IncrementOTPTries(ctx context.Context, id uint) error {
	return r.WithTransaction(func(tx *gorm.DB) error {
		res := tx.WithContext(ctx).
			Model(&models.AuthOTP{}).
			Where("id = ? AND used_at IS NULL", id).
			UpdateColumn("tries", gorm.Expr("tries + 1"))
		if res.Error != nil {
			return xerrors.Wrap(xerrors.ServerErr, "failed to increment otp tries", res.Error)
		}
		if res.RowsAffected == 0 {
			return xerrors.New(xerrors.Conflict, "otp already used")
		}
		return nil
	})
}
