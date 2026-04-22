package kafka

import (
	"context"
	"log"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
}

func NewProducer() *Producer {
	writer := &kafka.Writer{
		Addr:     kafka.TCP("localhost:9092"),
		Topic:    "reservation-events",
		Balancer: &kafka.LeastBytes{},
	}
	return &Producer{
		writer: writer,
	}
}

func (p *Producer) Send(
	ctx context.Context, key string, value []byte,
) error {
	err := p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(key),
		Value: value,
	})

	if err != nil {
		log.Println("Kafka SEND error: ", err)
		return err
	}
	return nil
}

func (p *Producer) Close() error {
	return p.writer.Close()
}
