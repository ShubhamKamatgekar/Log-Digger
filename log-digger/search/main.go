package main

import (
    "log"

    "log-digger/internal/db"
    "log-digger/internal/handlers"

    "github.com/gin-gonic/gin"
)

func main() {
    err := db.InitPostgres()

    if err != nil {
        log.Fatal(err)
    }

    r := gin.Default()

    r.GET("/search", handlers.SearchLogs)

    r.Run(":8090")
}
