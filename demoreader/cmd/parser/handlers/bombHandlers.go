package handlers

import (
	"github.com/WelintonJunior/yangcs/cmd/parser/context"
	dem "github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs"
)

type BombHandler struct{}

func NewBombHandler() *BombHandler {
	return &BombHandler{}
}

func (h *BombHandler) RegisterBombHandlers(p dem.Parser, match *context.MatchContext) {
}
