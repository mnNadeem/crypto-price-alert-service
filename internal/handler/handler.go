package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/dev/price-tracker/internal/coins"
	"github.com/dev/price-tracker/internal/repository"
	"github.com/dev/price-tracker/internal/validator"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	alerts *repository.AlertRepository
}

func New(alerts *repository.AlertRepository) *Handler {
	return &Handler{alerts: alerts}
}

func (h *Handler) Register(r *gin.Engine) {
	api := r.Group("/api")
	api.GET("/coins", h.listCoins)
	api.POST("/alerts", h.createAlert)
	api.GET("/alerts", h.listAlerts)
	api.DELETE("/alerts/:id", h.deleteAlert)
	api.GET("/stats", h.getStats)
}

func (h *Handler) listCoins(c *gin.Context) {
	c.JSON(http.StatusOK, coins.Supported)
}

func (h *Handler) createAlert(c *gin.Context) {
	var input validator.CreateAlertInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if err := validator.ValidateCreateAlert(input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": mapValidationError(err)})
		return
	}

	alert := validator.NormalizeCreateAlert(input)
	if err := h.alerts.Create(c.Request.Context(), &alert); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":     alert.ID,
		"status": "created",
	})
}

func (h *Handler) listAlerts(c *gin.Context) {
	alerts, err := h.alerts.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	type alertResponse struct {
		ID          uint    `json:"id"`
		Coin        string  `json:"coin"`
		TargetPrice float64 `json:"target_price"`
		Condition   string  `json:"condition"`
	}

	response := make([]alertResponse, 0, len(alerts))
	for _, alert := range alerts {
		response = append(response, alertResponse{
			ID:          alert.ID,
			Coin:        alert.Coin,
			TargetPrice: alert.TargetPrice,
			Condition:   string(alert.Condition),
		})
	}

	c.JSON(http.StatusOK, response)
}

func (h *Handler) deleteAlert(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid alert id"})
		return
	}

	if err := h.alerts.Delete(c.Request.Context(), uint(id)); err != nil {
		if errors.Is(err, repository.ErrAlertNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "alert not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func (h *Handler) getStats(c *gin.Context) {
	stats, err := h.alerts.Stats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, stats)
}

func mapValidationError(err error) string {
	switch {
	case errors.Is(err, validator.ErrInvalidEmail):
		return "invalid email"
	case errors.Is(err, validator.ErrInvalidCoin):
		return "invalid coin"
	case errors.Is(err, validator.ErrInvalidPrice):
		return "target price must be greater than 0"
	case errors.Is(err, validator.ErrInvalidCondition):
		return "condition must be above or below"
	default:
		return "invalid request"
	}
}
