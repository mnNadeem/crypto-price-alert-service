package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dev/price-tracker/internal/handler"
	"github.com/dev/price-tracker/internal/model"
	"github.com/dev/price-tracker/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Alert{}))

	alertRepo := repository.NewAlertRepository(db)
	h := handler.New(alertRepo)

	router := gin.New()
	h.Register(router)
	return router
}

func TestCreateAlert_Success(t *testing.T) {
	router := setupTestRouter(t)

	body := map[string]interface{}{
		"email":        "user@example.com",
		"coin":         "bitcoin",
		"target_price": 120000,
		"condition":    "above",
	}
	payload, err := json.Marshal(body)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/alerts", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)

	var response map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
	assert.Equal(t, "created", response["status"])
	assert.NotZero(t, response["id"])
}

func TestCreateAlert_ValidationError(t *testing.T) {
	router := setupTestRouter(t)

	body := map[string]interface{}{
		"email":        "user@example.com",
		"coin":         "invalid-coin",
		"target_price": 120000,
		"condition":    "above",
	}
	payload, err := json.Marshal(body)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/alerts", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)

	var response map[string]string
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
	assert.Equal(t, "invalid coin", response["error"])
}

func TestDeleteAlert_NotFound(t *testing.T) {
	router := setupTestRouter(t)

	req := httptest.NewRequest(http.MethodDelete, "/api/alerts/999", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}
