package handlers

import (
	"log"

	"github.com/WelintonJunior/yangcs/cmd/parser/context"
	"github.com/WelintonJunior/yangcs/domain"
	dem "github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs"
	"github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/common"
	"github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/events"
)

type RoundHandler struct{}

func NewRoundHandler() *RoundHandler {
	return &RoundHandler{}
}

func (h *RoundHandler) RegisterRoundHandlers(
	p dem.Parser,
	match *context.MatchContext,
) {

	p.RegisterEventHandler(func(e events.RoundStart) {
		round := &domain.Round{
			MatchID: uint(match.Match.MatchID),
			Number:  len(match.Rounds) + 1,
			Start:   p.GameState().IngameTick(),
		}

		match.Rounds = append(
			match.Rounds,
			round,
		)

		match.CurrentRound = round
	})

	p.RegisterEventHandler(func(e events.RoundFreezetimeEnd) {

		if match.CurrentRound == nil {
			return
		}

		match.CurrentRound.FreezeEnd =
			p.GameState().IngameTick()
	})

	p.RegisterEventHandler(func(e events.RoundEnd) {

		log.Println("Winner:", e.Winner)

		if e.WinnerState != nil {
			log.Println("WinnerState:", e.WinnerState.ClanName())
		} else {
			log.Println("WinnerState = nil")
		}

		log.Println("CT:", p.GameState().TeamCounterTerrorists().ClanName())
		log.Println("T :", p.GameState().TeamTerrorists().ClanName())

		if match.CurrentRound == nil {
			return
		}

		round := match.CurrentRound

		switch e.Winner {

		case common.TeamCounterTerrorists:
			round.WinnerSide = "CT"

			if e.WinnerState != nil {
				round.WinnerTeamName = e.WinnerState.ClanName()
			} else {
				round.WinnerTeamName = p.GameState().TeamCounterTerrorists().ClanName()
			}

		case common.TeamTerrorists:
			round.WinnerSide = "T"

			if e.WinnerState != nil {
				round.WinnerTeamName = e.WinnerState.ClanName()
			} else {
				round.WinnerTeamName = p.GameState().TeamTerrorists().ClanName()
			}

		default:
			round.WinnerSide = "UNKNOWN"
		}

		if winner, ok := match.Teams[round.WinnerTeamName]; ok {
			round.WinnerTeamID = winner.ID
		}

		log.Printf(
			"Winner: %s - TeamID: %d",
			round.WinnerTeamName,
			round.WinnerTeamID,
		)

		ctMoney := 0
		for _, player := range p.GameState().TeamCounterTerrorists().Members() {
			ctMoney += player.Money()
		}
		round.CTMoney = ctMoney

		tMoney := 0
		for _, player := range p.GameState().TeamTerrorists().Members() {
			tMoney += player.Money()
		}
		round.TMoney = tMoney

		// TODO:
		// round.Reason = e.Reason.String()

		match.CurrentRound = nil
	})
}
