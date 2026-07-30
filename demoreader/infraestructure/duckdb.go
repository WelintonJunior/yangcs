package infraestructure

import (
	"github.com/c0deltin/duckdb-driver/duckdb"
	"gorm.io/gorm"
)

var DuckDb *gorm.DB

func ConnectDuckDB() (*gorm.DB, error) {

	DuckDb, err := gorm.Open(duckdb.Open(""), &gorm.Config{})

	if err != nil {
		return nil, err
	}

	return DuckDb, nil
}

func GetDuckDB() *gorm.DB {
	return DuckDb
}
