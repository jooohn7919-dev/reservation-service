package service

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	appErrors "reservation-service/internal/errors"
	"reservation-service/internal/model"
	"reservation-service/internal/redis"
	"reservation-service/internal/repository"
	"reservation-service/internal/repository/postgres"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ReservationService struct {
	db         *pgxpool.Pool
	stockRepo  *postgres.StockRepository
	resRepo    *postgres.ReservationRepository
	stockCache *redis.StockCache
	outboxRepo *repository.OutboxRepository
}

func NewReservationService(
	db *pgxpool.Pool,
	stockRepo *postgres.StockRepository,
	resRepo *postgres.ReservationRepository,
	cache *redis.StockCache,
	outboxRepo *repository.OutboxRepository,
) *ReservationService {
	return &ReservationService{
		db:         db,
		stockRepo:  stockRepo,
		resRepo:    resRepo,
		stockCache: cache,
		outboxRepo: outboxRepo,
	}
}

// СОЗДАТЬ РЕЗЕРВ
func (s *ReservationService) CreateReservation(
	ctx context.Context,
	orderID, productID string,
	qty int) error {
	//1. Начинаем транзакцию
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("BEGIN TX: %w", err)
	}
	//Откат Транзакции
	defer tx.Rollback(ctx)

	//2. GetForUpdate: лочим строку в бд
	available, reserved, err := s.stockRepo.GetForUpdate(ctx, tx, productID)
	if err != nil {
		return err
	}

	//3. Проверка остатка
	if available < qty {
		return appErrors.ErrNotEnoughStock
	}
	//4. Считаем новые остатки
	newAvailable := available - qty
	newReserved := reserved + qty
	//5. Update stock
	err = s.stockRepo.Update(
		ctx, tx,
		productID,
		newAvailable, newReserved,
	)
	if err != nil {
		return fmt.Errorf("create reservation: %w", err)
	}

	//6.Create reservation
	reservationID, err := s.resRepo.Create(
		ctx, tx,
		orderID,
		productID,
		qty,
	)
	//Создаем событие
	event := model.ReservationCreatedEvent{
		Event:         "reservation_created",
		ReservationID: reservationID,
		OrderID:       orderID,
		ProductID:     productID,
		Qty:           qty,
		CreatedAt:     time.Now(),
	}
	// Записывем в outbox
	err = s.outboxRepo.CreateEvent(
		ctx,
		tx,
		"reservation_created",
		event,
	)
	if err != nil {
		return err
	}


	//7. Commit
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	//redis
	go func() {

		err := s.stockCache.SetAvailable(
			context.Background(),
			productID,
			newAvailable,
		)

		if err != nil {
			log.Println("redis set failed:", err)
		}

	}()
	return nil
}

// ОТМЕНИТЬ РЕЗЕРВАЦИЮ
func (s *ReservationService) CancelReservation(
	ctx context.Context,
	reservationID string,
) error {
	//1. begin tx
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	//2. Получаем reservation
	productID, qty, status, err :=
		s.resRepo.GetByID(
			ctx, tx, reservationID,
		)
	if err != nil {
		return err
	}

	//3. Проверка статуса
	if status != "ACTIVE" {
		return appErrors.ErrREservationNotActive
	}

	//4. Лочим сток
	available, reserved, err :=
		s.stockRepo.GetForUpdate(
			ctx, tx, productID,
		)
	if err != nil {
		return err
	}

	//5. Возвращаем товар
	newAvailable := available + qty
	newReserved := reserved - qty

	err = s.stockRepo.Update(
		ctx, tx,
		productID,
		newAvailable, newReserved,
	)
	if err != nil {
		return err
	}

	//6. меняем статус
	err = s.resRepo.UpdateStatus(
		ctx, tx,
		reservationID,
		"CANCELED",
	)
	if err != nil {
		return err
	}

	//7. Commit
	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	//redis
	go func() {

		err := s.stockCache.SetAvailable(
			context.Background(),
			productID,
			newAvailable,
		)

		if err != nil {
			log.Println("redis set failed:", err)
		}

	}()

	return nil
}

// ПОЛУЧИТЬ РЕЗЕРВЫ
func (s *ReservationService) GetReservation(
	ctx context.Context,
	reservationID string,
) (any, error) {

	query := `
		SELECT id, order_id, product_id, qty, status
		FROM reservations
		where id = $1
	`

	var res model.Reservation
	response := model.ReservationResponse{
		ID:        res.ID,
		OrderID:   res.OrderID,
		ProductID: res.ProductID,
		Qty:       res.Qty,
		Status:    res.Status,
	}

	err := s.db.QueryRow(ctx, query, reservationID).
		Scan(&res.ID, &res.OrderID, &res.ProductID, &res.Qty, &res.Status)
	if err != nil {

		if err == sql.ErrNoRows {
			return nil, appErrors.ErrReservationNotFound
		}

		return nil, err
	}

	return response, nil
}

// Получение актуального STOCK
func (s *ReservationService) GetAvailableStock(
	ctx context.Context,
	productID string,
) (int, error) {

	// Пробуем получить данные из Redis
	available, err :=
		s.stockCache.GetAvailable(ctx, productID)
	if err == nil {
		return available, nil
	}

	// Если в редисе пусто идем в БД
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	available, reserved, err := s.stockRepo.GetForUpdate(
		ctx, tx,
		productID,
	)
	if err != nil {
		return 0, err
	}

	_ = reserved

	err = tx.Commit(ctx)
	if err != nil {
		return 0, nil
	}

	// То что получили из БД кладем в Redis
	go func() {
		err := s.stockCache.SetAvailable(
			context.Background(),
			productID, available,
		)

		if err != nil {
			log.Println("redis set failed: ", err)
		}
	}()

	return available, nil
}
