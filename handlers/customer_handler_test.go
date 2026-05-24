package handlers_test

import (
	"CakeShopBackend/handlers"
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupCustomer() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()

	r.GET("/customers", handlers.GetCustomers)
	r.POST("/customers", handlers.CreateCustomer)

	return r
}

func TestCreateCustomer(t *testing.T) {
	r := setupCustomer()

	body := `{"name":"Rakhat","email":"rakhat@gmail.com"}`

	req, _ := http.NewRequest("POST", "/customers", bytes.NewBuffer([]byte(body)))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
}
