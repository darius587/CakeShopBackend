package handlers

import (
	"net/http"
	"strconv"

	"CakeShopBackend/config"
	"CakeShopBackend/models"

	"github.com/gin-gonic/gin"
)

func GetCakes(c *gin.Context) {
	var cakes []models.Cake

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit := 5
	offset := (page - 1) * limit

	minPrice := c.Query("min_price")

	query := config.DB

	if minPrice != "" {
		query = query.Where("price >= ?", minPrice)
	}

	query.Offset(offset).Limit(limit).Find(&cakes)

	c.JSON(http.StatusOK, cakes)
}

func CreateCake(c *gin.Context) {
	var cake models.Cake

	if err := c.ShouldBindJSON(&cake); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	if cake.Price <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Price must be > 0"})
		return
	}

	config.DB.Create(&cake)
	c.JSON(http.StatusOK, cake)
}

func GetCake(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var cake models.Cake
	if err := config.DB.First(&cake, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cake not found"})
		return
	}

	c.JSON(http.StatusOK, cake)
}

func UpdateCake(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var cake models.Cake
	if err := config.DB.First(&cake, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
		return
	}

	c.ShouldBindJSON(&cake)
	config.DB.Save(&cake)

	c.JSON(http.StatusOK, cake)
}

func SearchCake(c *gin.Context) {
	name := c.Query("name")

	var cakes []models.Cake

	config.DB.Where("name ILIKE ?", "%"+name+"%").Find(&cakes)

	c.JSON(200, cakes)
}

func DeleteCake(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	config.DB.Delete(&models.Cake{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
}
