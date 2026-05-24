package handlers

import (
	"CakeShopBackend/services"
	"net/http"
	"strconv"

	"CakeShopBackend/config"
	"CakeShopBackend/models"

	"github.com/gin-gonic/gin"
)

func GetOrders(c *gin.Context) {
	var orders []models.Order

	config.DB.Preload("Customer").Preload("Cake").Find(&orders)

	c.JSON(http.StatusOK, orders)
}

func CreateOrder(c *gin.Context) {
	var order models.Order

	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	if order.Quantity <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Quantity must be > 0"})
		return
	}

	order.Status = "pending"

	if err := config.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
		return
	}
	
	config.DB.Preload("Customer").Preload("Cake").First(&order, order.ID)

	result, err := services.SendOrderToDelivery(order.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Delivery service failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order":    order,
		"delivery": result,
	})
}

func GetOrderByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var order models.Order

	if err := config.DB.Preload("Customer").Preload("Cake").First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	c.JSON(http.StatusOK, order)
}

func UpdateOrderStatus(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var order models.Order

	if err := config.DB.First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	var input struct {
		Status string `json:"status"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	order.Status = input.Status
	config.DB.Save(&order)

	c.JSON(http.StatusOK, order)
}

func GetOrdersByCustomer(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var orders []models.Order

	config.DB.Preload("Customer").Preload("Cake").
		Where("customer_id = ?", id).
		Find(&orders)

	c.JSON(200, orders)
}

func DeleteOrder(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	config.DB.Delete(&models.Order{}, id)

	c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
}
