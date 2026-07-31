package context

import "github.com/WelintonJunior/yangcs/domain"

type MatchContext struct {
	Demo domain.Demo

	Match domain.Match

	Teams map[string]*domain.Team

	Players map[uint64]*domain.Player

	Weapons map[string]*domain.Weapon

	Rounds []*domain.Round

	CurrentRound *domain.Round

	Kills []*domain.Kill

	PlayerRoundStats []*domain.PlayerRoundStats
}

func NewMatchContext() *MatchContext {
	return &MatchContext{
		Players: make(map[uint64]*domain.Player),
		Rounds:  make([]*domain.Round, 0),
		Kills:   make([]*domain.Kill, 0),
		Teams:   make(map[string]*domain.Team),
		Weapons: make(map[string]*domain.Weapon),
	}
}
