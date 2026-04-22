package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	appErrors "reservation-service/internal/errors"
	"reservation-service/internal/response"
	"reservation-service/internal/service"
)

type ReservationHandler struct {
	service *service.ReservationService
}

func NewReservationHandler(
	service *service.ReservationService,
) *ReservationHandler {
	return &ReservationHandler{
		service: service,
	}
}

type CreateReservationRequest struct {
	OrderID   string `json:"order_id"`
	ProductID string `json:"product_id"`
	Qty       int    `json:"qty"`
}

type CreateReservationResponse struct {
	Message string `json:"message"`
}

func (h *ReservationHandler) CreateReservation(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req CreateReservationRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		response.Error(
			w,
			http.StatusBadRequest,
			"INVALID_REQUEST",
			"invalid request body",
		)
		return
	}

	if req.Qty <= 0 {
		response.Error(
			w,
			http.StatusBadRequest,
			"INVALID_QTY",
			"qty must be greater than 0",
		)
		return
	}
	//если orderID не передали -- создадим сами
	if req.OrderID == "" {
		req.OrderID = uuid.New().String()
	}

	ctx := r.Context()

	err = h.service.CreateReservation(
		ctx,
		req.OrderID,
		req.ProductID,
		req.Qty,
	)
	if err != nil {
		response.Error(
			w,
			http.StatusConflict,
			"CONFLICT",
			err.Error(),
		)
		return
	}

	response.JSON(
		w,
		http.StatusOK,
		map[string]string{
			"message": "reservation created",
		},
	)
}

func (h *ReservationHandler) CancelReservation(
	w http.ResponseWriter,
	r *http.Request,
) {
	reservationId := chi.URLParam(r, "id")
	if reservationId == "" {
		response.Error(
			w, http.StatusBadRequest,
			"INVALID_ID",
			"reservation_id is required!",
		)
		return
	}

	ctx := r.Context()
	err := h.service.CancelReservation(
		ctx, reservationId,
	)
	if err != nil {

		if errors.Is(err, appErrors.ErrReservationNotFound) {
			response.Error(
				w,
				http.StatusNotFound,
				"NOT_FOUND",
				"reservation not found",
			)
			return
		}

		response.Error(
			w,
			http.StatusConflict,
			"CONFLICT",
			err.Error(),
		)

		return
	}
	response.JSON(
		w,
		http.StatusOK,
		map[string]string{
			"message": "reservation canceled",
		},
	)
}

func (h *ReservationHandler) GetReservation(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := chi.URLParam(r, "id")

	data, err := h.service.GetReservation(r.Context(), id)
	if err != nil {
		response.Error(
			w, http.StatusNotFound,
			"NOT_FOUND",
			"reservation not found",
		)
		return
	}
	response.JSON(w, http.StatusOK, data)
}

func (h *ReservationHandler) GetAvailableStock(
	w http.ResponseWriter, r *http.Request,
) {
	productID := chi.URLParam(r, "product_id")

	if productID == "" {
		response.Error(
			w, http.StatusBadRequest,
			"INVALID_ID",
			"product_id required!",
		)
		return
	}
	available, err :=
		h.service.GetAvailableStock(
			r.Context(),
			productID,
		)
	if err != nil {
		response.Error(
			w, http.StatusInternalServerError,
			"ERROR",
			err.Error(),
		)
		return
	}
	response.JSON(
		w, http.StatusOK,
		map[string]int{
			"available": available,
		},
	)
}
