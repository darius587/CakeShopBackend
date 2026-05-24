package handlers_test

import (
	"CakeShopBackend/config"
	"CakeShopBackend/handlers"
	"CakeShopBackend/models"
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupOrder() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()

	r.GET("/orders", handlers.GetOrders)
	r.POST("/orders", handlers.CreateOrder)

	return r
}

func TestCreateOrder(t *testing.T) {
	customer := models.Customer{Name: "Test", Email: "t@mail.com"}
	config.DB.Create(&customer)

	cake := models.Cake{Name: "Cake", Price: 100}
	config.DB.Create(&cake)

	r := setupOrder()

	body := fmt.Sprintf(
		`{"customer_id":%d,"cake_id":%d,"quantity":2}`,
		customer.ID, cake.ID,
	)

	req, _ := http.NewRequest("POST", "/orders", bytes.NewBuffer([]byte(body)))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
}

func TestGetOrders(t *testing.T) {
	r := setupOrder()

	req, _ := http.NewRequest("GET", "/orders", nil)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
}
