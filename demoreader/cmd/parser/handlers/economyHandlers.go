package handlers

import (
	"github.com/WelintonJunior/yangcs/cmd/parser/context"
	dem "github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs"
)

type EconomyHandler struct{}

func NewEconomyHandler() *EconomyHandler {
	return &EconomyHandler{}
}

func (h *EconomyHandler) RegisterEconomyHandlers(p dem.Parser, match *context.MatchContext) {
}
