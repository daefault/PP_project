package gamefinishedconsumer

import (
    "context"
    "encoding/json"
    "log/slog"
    "time"
    "github.com/daefault/PP_Project/internal/models"
    "github.com/segmentio/kafka-go"
)

func (c *GameFinishedConsumer) Consume(ctx context.Context) {
    r := kafka.NewReader(kafka.ReaderConfig{
        Brokers:           c.kafkaBroker,
        GroupID:           "StatsService_group",
        Topic:             c.topicName,
        HeartbeatInterval: 3 * time.Second,
        SessionTimeout:    30 * time.Second,
    })
    defer r.Close()

    for {
        msg, err := r.ReadMessage(ctx)
        if err != nil {
            slog.Error("GameFinishedConsumer.consume error", "error", err.Error())
        }
        var event *models.GameFinish
        err = json.Unmarshal(msg.Value, &event)
        if err != nil {
            slog.Error("parce", "error", err)
            continue
        }
        err = c.playersStatsProcessor.Handle(ctx, event)
        if err != nil {
            slog.Error("Handle", "error", err)
        }
    }
}