package handlers

import (
	"github.com/WelintonJunior/yangcs/cmd/parser/context"
	"github.com/WelintonJunior/yangcs/domain"
	dem "github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs"
	"github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/common"
	"github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/events"
)

type WeaponHandler struct{}

func NewWeaponHandler() *WeaponHandler {
	return &WeaponHandler{}
}

func (h *WeaponHandler) RegisterWeaponHandlers(p dem.Parser, match *context.MatchContext) {

	p.RegisterEventHandler(func(e events.Kill) {

		if e.Weapon == nil {
			return
		}

		weapon := h.ensureWeapon(
			match,
			e.Weapon,
		)

		kill := &domain.Kill{
			WeaponID: weapon.ID,
			Headshot: e.IsHeadshot,
			Tick:     p.GameState().IngameTick(),
		}

		match.Kills = append(
			match.Kills,
			kill,
		)

	})
}

func (h *WeaponHandler) ensureWeapon(
	match *context.MatchContext,
	weapon *common.Equipment,
) *domain.Weapon {

	if weapon == nil {
		return nil
	}

	name := weapon.String()

	if saved, ok := match.Weapons[name]; ok {
		return saved
	}

	newWeapon := &domain.Weapon{
		Name: name,
	}

	match.Weapons[name] = newWeapon

	return newWeapon
}
