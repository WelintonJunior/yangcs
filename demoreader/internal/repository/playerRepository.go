package repository

import (
	"github.com/WelintonJunior/yangcs/domain"
	"gorm.io/gorm"
)

type PlayerRepository interface {
	CreateIfNameDontExist(player *domain.Player) error
}

type playerRepository struct {
	db *gorm.DB
}

func NewPlayerRepository(db *gorm.DB) PlayerRepository {
	return &playerRepository{db: db}
}

func (r *playerRepository) CreateIfNameDontExist(player *domain.Player) error {
	var existingPlayer domain.Player
	if err := r.db.Where("name = ?", player.Name).First(&existingPlayer).Error; err != nil {
		if err := r.db.Create(player).Error; err != nil {
			return err
		}
	}
	return nil
}
