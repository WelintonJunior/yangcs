package handlers

import (
	"github.com/WelintonJunior/yangcs/cmd/parser/context"
	dem "github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs"
)

type MatchHandler struct{}

func NewMatchHandler() *MatchHandler {
	return &MatchHandler{}
}

func (h *MatchHandler) RegisterMatchHandlers(p dem.Parser, match *context.MatchContext) {
}
