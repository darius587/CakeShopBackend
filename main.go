package main

import (
	"CakeShopBackend/config"
	"CakeShopBackend/handlers"
	"CakeShopBackend/models"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	config.DB.AutoMigrate(&models.Cake{}, &models.Customer{}, &models.Order{})

	r := gin.Default()

	r.GET("/cakes", handlers.GetCakes)
	r.POST("/cakes", handlers.CreateCake)
	r.GET("/cakes/:id", handlers.GetCake)
	r.PUT("/cakes/:id", handlers.UpdateCake)
	r.DELETE("/cakes/:id", handlers.DeleteCake)

	r.GET("/customers", handlers.GetCustomers)
	r.POST("/customers", handlers.CreateCustomer)
	
	r.GET("/orders", handlers.GetOrders)
	r.POST("/orders", handlers.CreateOrder)
	r.DELETE("/orders/:id", handlers.DeleteOrder)

	r.Run(":8080")
}
