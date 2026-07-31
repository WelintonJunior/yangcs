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
			h.ensureTeam(match, player)

			if saved, ok := match.Players[player.SteamID64]; ok {

				if player.TeamState != nil {
					saved.TeamName = player.TeamState.ClanName()
				}
			}
		}
	})
}

func (h *PlayerHandler) ensurePlayer(
	match *context.MatchContext,
	player *common.Player,
) {

	if player == nil {
		return
	}

	if player.IsBot {
		return
	}

	if player.Team == common.TeamSpectators ||
		player.Team == common.TeamUnassigned {
		return
	}

	if _, ok := match.Players[player.SteamID64]; ok {
		return
	}

	team := h.ensureTeam(match, player)

	teamName := ""

	if team != nil {
		teamName = team.Name
	}

	match.Players[player.SteamID64] = &domain.Player{
		Name:     player.Name,
		SteamID:  player.SteamID64,
		TeamName: teamName,
		RoleID:   0,
	}
}

func (h *PlayerHandler) ensureTeam(
	match *context.MatchContext,
	player *common.Player,
) *domain.Team {

	if player == nil {
		return nil
	}

	if player.TeamState == nil {
		return nil
	}

	teamName := player.TeamState.ClanName()

	if teamName == "" {
		return nil
	}

	if team, ok := match.Teams[teamName]; ok {
		return team
	}

	team := &domain.Team{
		Name: teamName,
	}

	match.Teams[teamName] = team

	return team
}
