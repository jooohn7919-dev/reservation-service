package app

import (
	"context"
	"log"
	"net/http"

	"reservation-service/internal/config"
	"reservation-service/internal/db"
	"reservation-service/internal/handler"
	"reservation-service/internal/kafka"
	"reservation-service/internal/middleware"
	redisClient "reservation-service/internal/redis"
	"reservation-service/internal/repository"
	"reservation-service/internal/repository/postgres"
	"reservation-service/internal/service"
	"reservation-service/internal/worker"

	"github.com/go-chi/chi/v5"
)

type App struct {
	Server *http.Server
	Worker *worker.OutboxWorker
}

func New() *App {

	cfg := config.Load()

	pool := db.NewPostgres(cfg)

	// repositories
	stockRepo := postgres.NewStockRepository()
	resRepo := postgres.NewreservationRepository()

	outboxRepo := repository.NewOutboxRepository(pool)

	// redis
	redisCli := redisClient.NewRedisClient(
		"localhost:6379",
	)

	stockCache := redisClient.NewStockCache(
		redisCli,
	)

	// kafka
	producer := kafka.NewProducer()

	outboxWorker :=
		worker.NewOutboxWorker(
			outboxRepo,
			producer,
		)

	// service
	reservationService :=
		service.NewReservationService(
			pool,
			stockRepo,
			resRepo,
			stockCache,
			outboxRepo,
		)

	// handler
	reservationHandler :=
		handler.NewReservationHandler(
			reservationService,
		)

	// router
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Logging)
	r.Use(middleware.Recovery)

	r.Get(
		"/stock/{product_id}",
		reservationHandler.GetAvailableStock,
	)

	r.Post(
		"/reservations",
		reservationHandler.CreateReservation,
	)

	r.Post(
		"/reservations/{id}/cancel",
		reservationHandler.CancelReservation,
	)

	r.Get(
		"/reservations/{id}",
		reservationHandler.GetReservation,
	)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	return &App{
		Server: srv,
		Worker: outboxWorker,
	}
}

func (a *App) Run(ctx context.Context) error {

	go a.Worker.Start(ctx)

	log.Println("Reservation Service STARTED on :8080")

	return a.Server.ListenAndServe()
}

func (a *App) Shutdown(ctx context.Context) error {

	log.Println("Shutting down server...")

	return a.Server.Shutdown(ctx)
}
