package handler

import (
	"errors"
	"net/http"

	"github.com/example/k8s-config-service/internal/domain"
	"github.com/example/k8s-config-service/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ConfigHandler holds HTTP handlers for config endpoints.
type ConfigHandler struct {
	svc    service.ConfigService
	logger *zap.Logger
}

// NewConfigHandler creates the handler with injected service.
func NewConfigHandler(svc service.ConfigService, logger *zap.Logger) *ConfigHandler {
	return &ConfigHandler{svc: svc, logger: logger}
}

// GetConfig handles GET /configs/:id
func (h *ConfigHandler) GetConfig(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}

	cfg, err := h.svc.GetConfig(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrConfigNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "config not found"})
			return
		}
		h.logger.Error("get config failed", zap.String("id", id), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, cfg)
}

// UpsertConfig handles POST /configs
func (h *ConfigHandler) UpsertConfig(c *gin.Context) {
	var req domain.UpsertConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cfg, err := h.svc.UpsertConfig(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidInput) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		h.logger.Error("upsert config failed", zap.String("id", req.ID), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, cfg)
}
