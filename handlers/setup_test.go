package handlers_test

import (
	"CakeShopBackend/config"
	"CakeShopBackend/models"
	"os"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestMain(m *testing.M) {

	os.Setenv("APP_ENV", "test")

	dsn := "host=localhost user=postgres password=201105 dbname=cakeshop_test port=5432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	config.DB = db

	config.DB.AutoMigrate(
		&models.User{},
		&models.Cake{},
		&models.Customer{},
		&models.Order{},
	)
	
	config.DB.Exec("DELETE FROM users")
	config.DB.Exec("DELETE FROM cakes")
	config.DB.Exec("DELETE FROM customers")
	config.DB.Exec("DELETE FROM orders")

	code := m.Run()
	os.Exit(code)
}
