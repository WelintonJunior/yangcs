package parser

import (
	"errors"
	"log"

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
	if err := s.SaveTeams(match); err != nil {
		return err
	}

	if err := s.SavePlayers(match); err != nil {
		return err
	}

	if err := s.SaveWeapons(match); err != nil {
		return err
	}

	if err := s.SaveMatch(match); err != nil {
		return err
	}

	if err := s.SaveRounds(match); err != nil {
		return err
	}

	// if err := s.SaveKills(match); err != nil {
	// 	return err
	// }

	return nil
}

func (s *Save) SaveRounds(match *context.MatchContext) error {

	for _, round := range match.Rounds {

		if team, ok := match.Teams[round.WinnerTeamName]; ok {
			round.WinnerTeamID = team.ID
		}

		log.Printf(
			"Winner: %s - TeamID: %d",
			round.WinnerTeamName,
			round.WinnerTeamID,
		)

		if err := s.db.Create(round).Error; err != nil {
			return err
		}
	}

	return nil
}

func (s *Save) SaveWeapons(match *context.MatchContext) error {

	for _, weapon := range match.Weapons {

		var existing domain.Weapon

		err := s.db.
			Where("name = ?", weapon.Name).
			First(&existing).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {

			if err := s.db.Create(weapon).Error; err != nil {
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

func (s *Save) SaveTeams(match *context.MatchContext) error {

	for _, team := range match.Teams {

		var existing domain.Team

		log.Printf(
			"Team: %s - ID: %d",
			team.Name,
			team.ID,
		)

		err := s.db.
			Where("name = ?", team.Name).
			First(&existing).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {

			if err := s.db.Create(team).Error; err != nil {
				return err
			}

			continue
		}

		if err != nil {
			return err
		}

		team.ID = existing.ID
	}

	return nil
}

func (s *Save) SaveMatch(match *context.MatchContext) error {
	if team, ok := match.Teams[match.Match.Team1Name]; ok {
		match.Match.Team1ID = team.ID
	}

	if team, ok := match.Teams[match.Match.Team2Name]; ok {
		match.Match.Team2ID = team.ID
	}

	if team, ok := match.Teams[match.Match.WinnerName]; ok {
		match.Match.WinnerID = team.ID
	}

	var existing domain.Match

	err := s.db.
		Where("match_id = ?", match.Match.MatchID).
		First(&existing).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {

		if err := s.db.Create(&match.Match).Error; err != nil {
			return err
		}

		return nil
	}

	if err != nil {
		return err
	}

	match.Match.ID = existing.ID

	return nil
}
