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
		// Popula dados gerais da partida na primeira rodada
		if match.Match.Team1Name != "" {
			return
		}

		match.Match.Team1Name = p.GameState().TeamCounterTerrorists().ClanName()
		match.Match.Team2Name = p.GameState().TeamTerrorists().ClanName()
	})

	p.RegisterEventHandler(func(e events.MatchStart) {
		// Aqui você pode popular dados adicionais da partida
		// como Event, Format, Stars, MatchURL que virão da HLTV
		// por enquanto deixamos vazio
	})

	p.RegisterEventHandler(func(e events.RoundEndOfficial) {
		// Aqui também podemos fazer lógica de finalização da partida
		// se necessário para o seu ML
	})
}
