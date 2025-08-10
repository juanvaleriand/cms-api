package main

import (
	"bytes"
	"cms-api/config/"
	"cms-api/routes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRegisterAndLoginFlow(t *testing.T) {
	os.Setenv("DATABASE_DSN", "host=localhost user=postgres password=postgres dbname=cms_api_test port=5432 sslmode=disable")
	db := config.InitDB()
	router := routes.SetupRouter(db)

	// Clean up tables before test
	db.Exec("TRUNCATE users RESTART IDENTITY CASCADE")

	// Register
	registerBody := map[string]interface{}{
		"username": "testuser",
		"password": "testpass",
		"role":     "author",
	}
	b, _ := json.Marshal(registerBody)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(b))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	assert.Equal(t, 201, w.Code)

	// Login
	loginBody := map[string]interface{}{
		"username": "testuser",
		"password": "testpass",
	}
	b, _ = json.Marshal(loginBody)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/login", bytes.NewBuffer(b))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	assert.Equal(t, 200, w.Code)

	// Parse token
	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	token := resp["token"].(string)
	assert.NotEmpty(t, token)

	// Access profile with token
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/profile", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)
	assert.Equal(t, 200, w.Code)
}
