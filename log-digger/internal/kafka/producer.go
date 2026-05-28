package kafkaimpl

import (
    "encoding/json"

    "github.com/confluentinc/confluent-kafka-go/kafka"
)

var Producer *kafka.Producer

func InitProducer() error {
    p, err := kafka.NewProducer(&kafka.ConfigMap{
        "bootstrap.servers": "localhost:9092",
    })

    if err != nil {
        return err
    }

    Producer = p
    return nil
}

func PublishLog(log interface{}) error {
    payload, err := json.Marshal(log)

    if err != nil {
        return err
    }

    topic := "logs"

    return Producer.Produce(&kafka.Message{
        TopicPartition: kafka.TopicPartition{
            Topic: &topic,
            Partition: kafka.PartitionAny,
        },
        Value: payload,
    }, nil)
}
