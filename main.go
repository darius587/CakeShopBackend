package main

import (
	"CakeShopBackend/config"
	"CakeShopBackend/handlers"
	"CakeShopBackend/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: false,
	}))

	r.POST("/auth/register", handlers.Register)
	r.POST("/login", handlers.Login)
	r.GET("/users/me", middleware.AuthMiddleware(), handlers.Me)

	r.GET("/cakes", middleware.AuthMiddleware(), handlers.GetCakes)
	r.POST("/cakes", middleware.AuthMiddleware(), handlers.CreateCake)
	r.GET("/cakes/:id", middleware.AuthMiddleware(), handlers.GetCake)
	r.PUT("/cakes/:id", middleware.AuthMiddleware(), handlers.UpdateCake)
	r.GET("/cakes/search", middleware.AuthMiddleware(), handlers.SearchCake)
	r.DELETE("/cakes/:id", middleware.AuthMiddleware(), handlers.DeleteCake)

	r.GET("/customers", middleware.AuthMiddleware(), handlers.GetCustomers)
	r.POST("/customers", middleware.AuthMiddleware(), handlers.CreateCustomer)
	r.GET("/customers/:id", middleware.AuthMiddleware(), handlers.GetCustomerByID)
	r.PUT("/customers/:id", middleware.AuthMiddleware(), handlers.UpdateCustomer)
	r.DELETE("/customers/:id", middleware.AuthMiddleware(), handlers.DeleteCustomer)

	r.GET("/orders", middleware.AuthMiddleware(), handlers.GetOrders)
	r.POST("/orders", middleware.AuthMiddleware(), handlers.CreateOrder)
	r.GET("/orders/:id", middleware.AuthMiddleware(), handlers.GetOrderByID)
	r.PUT("/orders/:id/status", middleware.AuthMiddleware(), handlers.UpdateOrderStatus)
	r.GET("/orders/customer/:id", middleware.AuthMiddleware(), handlers.GetOrdersByCustomer)
	r.DELETE("/orders/:id", middleware.AuthMiddleware(), handlers.DeleteOrder)

	r.GET("/dashboard", middleware.AuthMiddleware(), func(c *gin.Context) {
		user, _ := c.Get("username")
		c.JSON(200, gin.H{"message": "Welcome " + user.(string)})
	})

	r.Run(":8080")
}
