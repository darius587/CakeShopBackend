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

func setupAuth() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()

	r.POST("/auth/register", handlers.Register)
	r.POST("/login", handlers.Login)

	return r
}

func TestRegister(t *testing.T) {
	r := setupAuth()

	body := `{"username":"test1","password":"0000"}`

	req, _ := http.NewRequest("POST", "/auth/register", bytes.NewBuffer([]byte(body)))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
}

func TestLogin(t *testing.T) {
	r := setupAuth()

	reg := `{"username":"login1","password":"1234"}`
	req1, _ := http.NewRequest("POST", "/auth/register", bytes.NewBuffer([]byte(reg)))
	req1.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(httptest.NewRecorder(), req1)

	login := `{"username":"login1","password":"1234"}`
	req2, _ := http.NewRequest("POST", "/login", bytes.NewBuffer([]byte(login)))
	req2.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req2)

	assert.Equal(t, 200, w.Code)
}

func TestDuplicateRegister(t *testing.T) {
	r := setupAuth()

	body := `{"username":"dup","password":"1234"}`

	req1, _ := http.NewRequest("POST", "/auth/register", bytes.NewBuffer([]byte(body)))
	req1.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(httptest.NewRecorder(), req1)

	req2, _ := http.NewRequest("POST", "/auth/register", bytes.NewBuffer([]byte(body)))
	req2.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req2)

	assert.Equal(t, 400, w.Code)
}
