package main

import (
    "log"

    "log-digger/internal/handlers"
    kafkaimpl "log-digger/internal/kafka"

    "github.com/gin-gonic/gin"
)

func main() {
    err := kafkaimpl.InitProducer()

    if err != nil {
        log.Fatal(err)
    }

    r := gin.Default()

    r.POST("/logs", handlers.IngestLog)

    r.Run(":8080")
}
