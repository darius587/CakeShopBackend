package handlers_test

import (
	"CakeShopBackend/config"
	"CakeShopBackend/handlers"
	"CakeShopBackend/models"
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupCake() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()

	r.GET("/cakes", handlers.GetCakes)
	r.POST("/cakes", handlers.CreateCake)
	r.GET("/cakes/search", handlers.SearchCake)
	r.PUT("/cakes/:id", handlers.UpdateCake)
	r.DELETE("/cakes/:id", handlers.DeleteCake)

	return r
}

func TestCreateCake(t *testing.T) {
	r := setupCake()

	body := `{"name":"cake","price":100}`

	req, _ := http.NewRequest("POST", "/cakes", bytes.NewBuffer([]byte(body)))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
}

func TestGetCakes(t *testing.T) {
	r := setupCake()

	req, _ := http.NewRequest("GET", "/cakes", nil)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
}

func TestSearchCake(t *testing.T) {
	config.DB.Create(&models.Cake{Name: "Chocolate", Price: 120})

	r := setupCake()

	req, _ := http.NewRequest("GET", "/cakes/search?name=Chocolate", nil)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
}

func TestUpdateCake(t *testing.T) {
	config.DB.Create(&models.Cake{Name: "Old", Price: 100})

	r := setupCake()

	body := `{"name":"Chocolate","price":3200}`

	req, _ := http.NewRequest("PUT", "/cakes/1", bytes.NewBuffer([]byte(body)))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
}
