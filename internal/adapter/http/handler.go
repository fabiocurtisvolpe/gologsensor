package http

import (
	"log-sensor/internal/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LogSensorHandler struct {
	createUC *usecase.CreateLogSensorUseCase
}

func NewLogSensorHandler(r *gin.Engine, uc *usecase.CreateLogSensorUseCase) {
	h := &LogSensorHandler{createUC: uc}
	r.POST("/logs", h.CreateLog)
}

type createLogRequest struct {
	Payload string `json:"payload" binding:"required"`
}

func (h *LogSensorHandler) CreateLog(c *gin.Context) {
	var req createLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.createUC.Execute(req.Payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusCreated)
}
