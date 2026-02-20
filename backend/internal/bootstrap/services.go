package bootstrap

import (
	"github.com/ChoKssa/war-asset/internal/database/repository"
	"gorm.io/gorm"
)

type Services struct {
	Repo *repository.Repository
}

func NewServices(db *gorm.DB) *Services {
	return &Services{
		Repo: &repository.Repository{DB: db},
	}
}
