package handlers

import (
	"github.com/WelintonJunior/yangcs/cmd/parser/context"
	"github.com/WelintonJunior/yangcs/domain"
	dem "github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs"
	"github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/common"
	"github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/events"
)

type PlayerHandler struct{}

func NewPlayerHandler() *PlayerHandler {
	return &PlayerHandler{}
}

func (h *PlayerHandler) RegisterPlayerHandlers(p dem.Parser, match *context.MatchContext) {

	p.RegisterEventHandler(func(e events.PlayerConnect) {
		if e.Player == nil {
			return
		}

		h.ensurePlayer(match, e.Player)
	})

	p.RegisterEventHandler(func(e events.RoundStart) {

		for _, player := range p.GameState().Participants().Playing() {

			if player == nil {
				continue
			}

			h.ensurePlayer(match, player)
		}
	})
}

func (h *PlayerHandler) ensurePlayer(match *context.MatchContext, player *common.Player) {

	if player == nil {
		return
	}

	if _, ok := match.Players[player.SteamID64]; ok {
		return
	}

	teamName := ""

	if player.TeamState != nil {
		teamName = player.TeamState.ClanName()
	}

	match.Players[player.SteamID64] = &domain.Player{
		Name:     player.Name,
		SteamID:  player.SteamID64,
		TeamName: teamName,
		RoleID:   0,
	}
}
