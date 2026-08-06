package infraestructure

import (
	"github.com/WelintonJunior/yangcs/domain"
	"gorm.io/gorm"
)

func MigrateUp(Db *gorm.DB) {
	// ordem respeita dependências de chaves estrangeiras
	Db.AutoMigrate(
		&domain.Weapon{},
		&domain.Role{},
		&domain.Team{},
		&domain.Player{},
		&domain.Match{},
		&domain.Maps{},
		&domain.Demo{},
		&domain.Round{},
		&domain.Kill{},
		&domain.PlayerRoundStats{},
	)
}

func MigrateDown(Db *gorm.DB) {
	// drop na ordem inversa para evitar violação de FK
	Db.Migrator().DropTable(
		&domain.PlayerRoundStats{},
		&domain.Kill{},
		&domain.Round{},
		&domain.Maps{},
		// &domain.Demo{},
		&domain.Match{},
		&domain.Player{},
		&domain.Team{},
		&domain.Role{},
		&domain.Weapon{},
	)
}
