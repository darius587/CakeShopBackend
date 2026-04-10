package main

import (
	"CakeShopBackend/config"
	"CakeShopBackend/handlers"
	"CakeShopBackend/middleware"
	"CakeShopBackend/models"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	config.DB.AutoMigrate(&models.Cake{}, &models.Customer{}, &models.Order{})

	r := gin.Default()

	r.POST("/login", handlers.Login)

	r.GET("/cakes", middleware.AuthMiddleware(), handlers.GetCakes)
	r.POST("/cakes", middleware.AuthMiddleware(), handlers.CreateCake)
	r.GET("/cakes/:id", middleware.AuthMiddleware(), handlers.GetCake)
	r.PUT("/cakes/:id", middleware.AuthMiddleware(), handlers.UpdateCake)
	r.DELETE("/cakes/:id", middleware.AuthMiddleware(), handlers.DeleteCake)

	r.GET("/customers", middleware.AuthMiddleware(), handlers.GetCustomers)
	r.POST("/customers", middleware.AuthMiddleware(), handlers.CreateCustomer)

	r.GET("/orders", middleware.AuthMiddleware(), handlers.GetOrders)
	r.POST("/orders", middleware.AuthMiddleware(), handlers.CreateOrder)
	r.DELETE("/orders/:id", middleware.AuthMiddleware(), handlers.DeleteOrder)

	r.GET("/dashboard", middleware.AuthMiddleware(), func(c *gin.Context) {
		user, _ := c.Get("username")
		c.JSON(200, gin.H{"message": "Welcome " + user.(string)})
	})

	r.Run(":8080")
}
