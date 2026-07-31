package handlers

import (
	"github.com/WelintonJunior/yangcs/cmd/parser/context"
	dem "github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs"
	"github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/events"
)

type MatchHandler struct{}

func NewMatchHandler() *MatchHandler {
	return &MatchHandler{}
}

func (h *MatchHandler) RegisterMatchHandlers(
	p dem.Parser,
	match *context.MatchContext,
) {

	p.RegisterEventHandler(func(e events.RoundStart) {

		if match.Match.Team1Name != "" {
			return
		}

		match.Match.Team1Name = p.GameState().TeamCounterTerrorists().ClanName()
		match.Match.Team2Name = p.GameState().TeamTerrorists().ClanName()
		match.Match.MapName = p.Header().MapName
	})

	p.RegisterEventHandler(func(e events.MatchStart) {

		ct := p.GameState().TeamCounterTerrorists()
		t := p.GameState().TeamTerrorists()

		match.Match.MapName = p.Header().MapName

		// Guarda os nomes dos times.
		match.Match.Team1Name = ct.ClanName()
		match.Match.Team2Name = t.ClanName()

		// Esses campos serão preenchidos futuramente pela HLTV.
		//
		// match.Match.MatchID
		// match.Match.Event
		// match.Match.MatchDate
		// match.Match.Format
		// match.Match.Stars
		// match.Match.MatchURL
	})

	// Ao final da partida temos o placar definitivo.
	p.RegisterEventHandler(func(e events.RoundEndOfficial) {

		ct := p.GameState().TeamCounterTerrorists()
		t := p.GameState().TeamTerrorists()

		match.Match.Score1 = ct.Score()
		match.Match.Score2 = t.Score()
		match.Match.RoundsPlayed = ct.Score() + t.Score()

		if ct.Score() > t.Score() {
			match.Match.WinnerSide = "CT"
			match.Match.WinnerName = ct.ClanName()
		} else {
			match.Match.WinnerSide = "T"
			match.Match.WinnerName = t.ClanName()
		}
	})
}
