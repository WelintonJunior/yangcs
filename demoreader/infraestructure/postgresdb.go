package infraestructure

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var Db *gorm.DB

func ConnectDB() (*gorm.DB, error) {

	dsn := "host=localhost user=postgres password=1234 dbname=yangcs port=5432 sslmode=disable TimeZone=America/Sao_Paulo"
	Db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		return nil, err
	}

	return Db, nil
}

func GetDB() *gorm.DB {
	return Db
}
