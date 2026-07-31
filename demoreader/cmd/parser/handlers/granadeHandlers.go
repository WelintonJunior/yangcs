package handlers

import (
	"github.com/WelintonJunior/yangcs/cmd/parser/context"
	dem "github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs"
)

type GranadeHandler struct{}

func NewGranadeHandler() *GranadeHandler {
	return &GranadeHandler{}
}

func (h *GranadeHandler) RegisterGranadeHandlers(p dem.Parser, match *context.MatchContext) {
}
