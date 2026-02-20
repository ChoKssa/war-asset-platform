package repository

import (
	"gorm.io/gorm"
)

type Repository struct {
	DB *gorm.DB
}

func (r *Repository) WithTransaction(txFunc func(tx *gorm.DB) error) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		return txFunc(tx)
	})
}

func New(db *gorm.DB) *Repository {
	return &Repository{
		DB: db,
	}
}
