package handlers

import (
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

func (h *RoundHandler) RegisterRoundHandlers(p dem.Parser, match *context.MatchContext) {

	p.RegisterEventHandler(func(e events.RoundStart) {

		round := &domain.Round{
			Number: len(match.Rounds) + 1,
			Start:  p.GameState().IngameTick(),
		}

		match.Rounds = append(match.Rounds, round)
	})

	p.RegisterEventHandler(func(e events.RoundFreezetimeEnd) {

		if len(match.Rounds) == 0 {
			return
		}

		round := match.Rounds[len(match.Rounds)-1]

		round.FreezeEnd = p.GameState().IngameTick()
	})

	p.RegisterEventHandler(func(e events.RoundEnd) {

		if len(match.Rounds) == 0 {
			return
		}

		round := match.Rounds[len(match.Rounds)-1]

		switch e.Winner {
		case common.TeamCounterTerrorists:
			round.WinnerSide = "CT"
		case common.TeamTerrorists:
			round.WinnerSide = "T"
		default:
			round.WinnerSide = "Unknown"
		}

		round.WinnerSide = round.WinnerSide

		// TODO:
		// round.Reason = convertRoundEndReason(e.Reason)

		// Economia do fim do round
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
	})
}
