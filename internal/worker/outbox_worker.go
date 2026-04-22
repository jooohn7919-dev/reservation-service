package worker

import (
	"context"
	"log"
	"reservation-service/internal/kafka"
	"reservation-service/internal/repository"
	"time"
)

type OutboxWorker struct {
	repo     *repository.OutboxRepository
	producer *kafka.Producer
}

func NewOutboxWorker(
	repo *repository.OutboxRepository,
	producer *kafka.Producer,
) *OutboxWorker {
	return &OutboxWorker{
		repo:     repo,
		producer: producer,
	}
}

func (w *OutboxWorker) Start(
	ctx context.Context,
) {
	ticker := time.NewTicker(5 * time.Second)

	defer ticker.Stop()

	log.Println("OUTBOX WORKER started")

	for {
		select {
		case <-ctx.Done():
			log.Println("OUTBOX WORKER stopped")
			return
		case <-ticker.C:
			w.process(ctx)
		}
	}
}

func (w *OutboxWorker) process(
	ctx context.Context,
) {
	events, err := w.repo.GetNewEvents(ctx, 10)
	if err != nil {
		log.Println("get events error:", err)
		return
	}

	for _, e := range events {
		//Пока просто логируем
		log.Println(
			"SENDING EVENT:",
			e.EventType,
		)

		err := w.producer.Send(
			ctx,
			e.ID,
			e.PayLoad,
		)

		if err != nil {
			log.Println(
				"Kafka send error:",
				err,
			)
			return
		}

		err = w.repo.MarkAsSent(
			ctx,
			e.ID,
		)

		if err != nil {
			log.Println(
				"mark sent error:",
				err,
			)
		}
	}

}
