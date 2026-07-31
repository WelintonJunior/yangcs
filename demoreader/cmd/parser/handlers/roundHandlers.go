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

func (h *RoundHandler) RegisterRoundHandlers(
	p dem.Parser,
	match *context.MatchContext,
) {

	p.RegisterEventHandler(func(e events.RoundStart) {

		round := &domain.Round{
			MatchID: match.Match.ID,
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

		if match.CurrentRound == nil {
			return
		}

		switch e.Winner {

		case common.TeamCounterTerrorists:
			match.CurrentRound.WinnerSide = "CT"

		case common.TeamTerrorists:
			match.CurrentRound.WinnerSide = "T"

		default:
			match.CurrentRound.WinnerSide = "UNKNOWN"
		}

		ctMoney := 0

		for _, player := range p.GameState().
			TeamCounterTerrorists().
			Members() {

			ctMoney += player.Money()
		}

		tMoney := 0

		for _, player := range p.GameState().
			TeamTerrorists().
			Members() {

			tMoney += player.Money()
		}

		match.CurrentRound.CTMoney = ctMoney
		match.CurrentRound.TMoney = tMoney

		// Depois podemos mapear o enum corretamente
		// match.CurrentRound.Reason = e.Reason.String()

		// encerra round atual
		match.CurrentRound = nil
	})
}
