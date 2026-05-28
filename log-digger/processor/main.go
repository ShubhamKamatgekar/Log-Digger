package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"

    "log-digger/internal/db"
    "log-digger/internal/models"

    "github.com/confluentinc/confluent-kafka-go/kafka"
)

func main() {
    err := db.InitPostgres()

    if err != nil {
        log.Fatal(err)
    }

    consumer, err := kafka.NewConsumer(&kafka.ConfigMap{
        "bootstrap.servers": "localhost:9092",
        "group.id":          "log-processors",
        "auto.offset.reset": "earliest",
    })

    if err != nil {
        log.Fatal(err)
    }

    consumer.SubscribeTopics([]string{"logs"}, nil)

    fmt.Println("Processor started...")

    for {
        msg, err := consumer.ReadMessage(-1)

        if err != nil {
            fmt.Println(err)
            continue
        }

        var logEvent models.LogEvent

        err = json.Unmarshal(msg.Value, &logEvent)

        if err != nil {
            fmt.Println(err)
            continue
        }

        _, err = db.Conn.Exec(
            context.Background(),
            `INSERT INTO logs(id, service, level, message, timestamp)
             VALUES($1, $2, $3, $4, $5)`,
            logEvent.ID,
            logEvent.Service,
            logEvent.Level,
	    logEvent.Message,
            logEvent.Timestamp,
        )

        if err != nil {
            fmt.Println(err)
            continue
        }

        fmt.Println("Stored log:", logEvent.Message)
    }
}
