package context

import "github.com/WelintonJunior/yangcs/domain"

type MatchContext struct {
	Demo domain.Demo

	Match domain.Match

	Map map[string]*domain.Maps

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
		Map:     make(map[string]*domain.Maps),
		Weapons: make(map[string]*domain.Weapon),
	}
}
