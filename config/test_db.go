package config

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func SetupTestDB() {
	dsn := "host=localhost user=postgres password=201105 dbname=cakeshop_test port=5432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	DB = db
}
