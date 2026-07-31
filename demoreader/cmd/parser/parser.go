package parser

import (
	"os"

	"github.com/WelintonJunior/yangcs/cmd/parser/context"
	"github.com/WelintonJunior/yangcs/cmd/parser/handlers"
	dem "github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs"
	"gorm.io/gorm"
)

type DemoParser struct {
	db *gorm.DB

	playerHandler *handlers.PlayerHandler
	roundHandler  *handlers.RoundHandler
	killHandler   *handlers.KillHandler
	weaponHandler *handlers.WeaponHandler

	save *Save
}

func New(db *gorm.DB) *DemoParser {
	return &DemoParser{
		db: db,

		playerHandler: handlers.NewPlayerHandler(),
		roundHandler:  handlers.NewRoundHandler(),
		killHandler:   handlers.NewKillHandler(),
		weaponHandler: handlers.NewWeaponHandler(),

		save: NewSave(db),
	}
}

func (p *DemoParser) Parse(path string) error {

	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	parser := dem.NewParser(file)
	defer parser.Close()

	match := context.NewMatchContext()

	p.registerHandlers(parser, match)

	if err := parser.ParseToEnd(); err != nil {
		return err
	}

	return p.save.Save(match)
}

func (p *DemoParser) registerHandlers(parser dem.Parser, match *context.MatchContext) {

	p.playerHandler.RegisterPlayerHandlers(parser, match)

	p.roundHandler.RegisterRoundHandlers(parser, match)

	p.killHandler.RegisterKillHandlers(parser, match)

	p.weaponHandler.RegisterWeaponHandlers(parser, match)
}
