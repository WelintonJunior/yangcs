package handlers

import (
	"github.com/WelintonJunior/yangcs/cmd/parser/context"
	dem "github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs"
)

type DamageHandler struct{}

func NewDamageHandler() *DamageHandler {
	return &DamageHandler{}
}

func (h *DamageHandler) RegisterDamageHandlers(p dem.Parser, match *context.MatchContext) {
}
