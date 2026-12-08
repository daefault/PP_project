package gameProducer

import (
    "fmt"
    "github.com/segmentio/kafka-go"
)

type GameProducer struct {
    writer *kafka.Writer
}

func NewGameProducer(host string, port int, topic string) *GameProducer {
    return &GameProducer{
        writer: &kafka.Writer{
            Addr: kafka.TCP(fmt.Sprintf("%s:%d", host, port)),
            Topic: topic,
        },
    }
}