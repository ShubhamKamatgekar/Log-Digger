package main

import (
    "log"

    "log-digger/internal/db"
    "log-digger/internal/handlers"
    kafkaimpl "log-digger/internal/kafka"
//    redisclient "log-digger/internal/redis"

    "github.com/gin-gonic/gin"
)

func main() {
    err := db.InitPostgres()
    if err != nil {
        log.Fatal(err)
    }

 //   redisclient.InitRedis()

    err = kafkaimpl.InitProducer()
    if err != nil {
        log.Fatal(err)
    }

    r := gin.Default()

    r.POST("/jobs", handlers.SubmitJob)

    r.Run(":8080")
}
