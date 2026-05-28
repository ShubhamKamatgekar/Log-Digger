package handlers

import (
    "net/http"
    "time"

    kafkaimpl "log-digger/internal/kafka"
    "log-digger/internal/models"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

func IngestLog(c *gin.Context) {
    var req struct {
        Service string `json:"service"`
        Level   string `json:"level"`
        Message string `json:"message"`
    }

    if err := c.BindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": err.Error(),
        })
        return
    }

    event := models.LogEvent{
        ID:        uuid.New().String(),
        Service:   req.Service,
        Level:     req.Level,
        Message:   req.Message,
        Timestamp: time.Now(),
    }

    err := kafkaimpl.PublishLog(event)

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "status": "log queued",
    })
}
