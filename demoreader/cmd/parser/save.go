package parser

import (
	"errors"

	"github.com/WelintonJunior/yangcs/cmd/parser/context"
	"github.com/WelintonJunior/yangcs/domain"
	"gorm.io/gorm"
)

type Save struct {
	db *gorm.DB
}

func NewSave(db *gorm.DB) *Save {
	return &Save{
		db: db,
	}
}

func (s *Save) Save(match *context.MatchContext) error {
	if err := s.SavePlayers(match); err != nil {
		return err
	}

	// if err := s.SaveTeams(match); err != nil {
	// 	return err
	// }

	// if err := s.SaveRounds(match); err != nil {
	// 	return err
	// }

	// if err := s.SaveKills(match); err != nil {
	// 	return err
	// }

	return nil
}

func (s *Save) SavePlayers(match *context.MatchContext) error {

	for _, player := range match.Players {

		var existing domain.Player

		err := s.db.
			Where("steam_id = ?", player.SteamID).
			First(&existing).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {

			if err := s.db.Create(player).Error; err != nil {
				return err
			}

			continue
		}

		if err != nil {
			return err
		}
	}

	return nil
}
