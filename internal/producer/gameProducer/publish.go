package gameProducer

import (
    "context"
    "encoding/json"
    "github.com/daefault/PP_Project/internal/models"
    "github.com/segmentio/kafka-go"
)

func (p *GameProducer) Publish(ctx context.Context, event models.GameFinish) error {
    b, err := json.Marshal(event)
    if err != nil {
        return err
    }

    return p.writer.WriteMessages(ctx, kafka.Message{Value: b})
}