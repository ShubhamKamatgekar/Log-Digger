package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "log-digger/internal/db"
    redisclient "log-digger/internal/redis"

    "github.com/confluentinc/confluent-kafka-go/kafka"
)

func main() {
    err := db.InitPostgres()
    if err != nil {
        log.Fatal(err)
    }

    redisclient.InitRedis()

    consumer, err := kafka.NewConsumer(&kafka.ConfigMap{
        "bootstrap.servers": "localhost:9092",
        "group.id":          "workers",
        "auto.offset.reset": "earliest",
    })

    if err != nil {
        log.Fatal(err)
    }

    consumer.SubscribeTopics([]string{"jobs"}, nil)

    fmt.Println("Worker started...")

    for {
        msg, err := consumer.ReadMessage(-1)

        if err != nil {
            fmt.Println(err)
            continue
        }

        jobID := string(msg.Value)

        fmt.Println("Processing Job:", jobID)

        redisclient.Client.Set(redisclient.Ctx,
            jobID,
            "processing",
            time.Minute,
        )

        time.Sleep(3 * time.Second)

        _, err = db.Conn.Exec(context.Background(),
            `UPDATE jobs SET status='completed'
             WHERE id=$1`,
            jobID,
        )
}
