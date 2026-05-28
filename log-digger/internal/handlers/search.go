package handlers

import (
    "context"
    "net/http"

    "log-digger/internal/db"
    "log-digger/internal/models"

    "github.com/gin-gonic/gin"
)

func SearchLogs(c *gin.Context) {
    query := c.Query("q")

    rows, err := db.Conn.Query(
        context.Background(),
        `SELECT id, service, level, message, timestamp
         FROM logs
         WHERE to_tsvector('english', message)
         @@ plainto_tsquery($1)
         ORDER BY timestamp DESC
         LIMIT 100`,
        query,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": err.Error(),
        })
        return
    }

    defer rows.Close()

    var logs []models.LogEvent

    for rows.Next() {
        var l models.LogEvent

        rows.Scan(
            &l.ID,
            &l.Service,
            &l.Level,
            &l.Message,
            &l.Timestamp,
        )

        logs = append(logs, l)
    }

    c.JSON(http.StatusOK, logs)
}
