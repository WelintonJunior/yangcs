package handlers

import (
	"github.com/WelintonJunior/yangcs/cmd/parser/context"
	dem "github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs"
)

type KillHandler struct{}

func NewKillHandler() *KillHandler {
	return &KillHandler{}
}

func (h *KillHandler) RegisterKillHandlers(
	p dem.Parser,
	match *context.MatchContext,
) {

}
