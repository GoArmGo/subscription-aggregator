package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/GoArmGo/subscription-aggregator/internal/app"
	"github.com/GoArmGo/subscription-aggregator/internal/domain"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type SubscriptionHandler struct {
	service app.SubscriptionService
}

func NewSubscriptionHandler(service app.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{service: service}
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(map[string]string{"error": message}); err != nil {
		slog.Error("failed to write error response", "error", err)
	}
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Error("failed to write json response", "error", err)
	}
}

func mapDomainErrorToHTTP(err error) (int, string) {
	if errors.Is(err, domain.ErrNotFound) {
		return http.StatusNotFound, err.Error()
	}
	if errors.Is(err, domain.ErrValidationFailed) || errors.Is(err, domain.ErrInvalidPeriod) {
		return http.StatusBadRequest, err.Error()
	}
	slog.Error("internal server error", "error", err)
	return http.StatusInternalServerError, "Internal Server Error"
}

func parseAndNormalizeDate(monthYear string) (time.Time, error) {
	t, err := time.Parse("01-2006", monthYear)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: invalid date format (expected MM-YYYY)", domain.ErrValidationFailed)
	}
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), nil
}

type CreateSubscriptionRequest struct {
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
	UserID      string `json:"user_id"`
	StartDate   string `json:"start_date"`
}

type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name,omitempty"`
	Price       *int    `json:"price,omitempty"`
	EndDate     *string `json:"end_date,omitempty"`
}

type SubscriptionResponse struct {
	ID          string `json:"id"`
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
	UserID      string `json:"user_id"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date,omitempty"`
}

// конвертирует доменную сущность в DTO
func newSubscriptionResponse(sub *domain.Subscription) SubscriptionResponse {
	resp := SubscriptionResponse{
		ID:          sub.ID.String(),
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserID:      sub.UserID.String(),
		StartDate:   sub.StartDate.Format("01-2006"),
	}
	if sub.EndDate != nil {
		resp.EndDate = sub.EndDate.Format("01-2006")
	}
	return resp
}

// создает новую подписку
func (h *SubscriptionHandler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	var req CreateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid User ID format")
		return
	}

	startDate, err := parseAndNormalizeDate(req.StartDate)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	sub := domain.NewSubscription(req.ServiceName, req.Price, userID, startDate)

	if err := h.service.Create(r.Context(), sub); err != nil {
		code, msg := mapDomainErrorToHTTP(err)
		respondWithError(w, code, msg)
		return
	}

	respondWithJSON(w, http.StatusCreated, newSubscriptionResponse(sub))
}

// получает подписку по ID
func (h *SubscriptionHandler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid Subscription ID format")
		return
	}

	sub, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		code, msg := mapDomainErrorToHTTP(err)
		respondWithError(w, code, msg)
		return
	}

	respondWithJSON(w, http.StatusOK, newSubscriptionResponse(sub))
}

// обновить подписку
func (h *SubscriptionHandler) UpdateSubscription(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid Subscription ID format")
		return
	}

	var req UpdateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// получаем существующую подписку
	sub, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		code, msg := mapDomainErrorToHTTP(err)
		respondWithError(w, code, msg)
		return
	}

	// обновляем поля, если они предоставлены
	if req.ServiceName != nil {
		sub.ServiceName = *req.ServiceName
	}
	if req.Price != nil {
		sub.Price = *req.Price
	}
	if req.EndDate != nil {
		endDate, err := parseAndNormalizeDate(*req.EndDate)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, err.Error())
			return
		}
		sub.EndDate = &endDate
	}

	// сохраняем обновление
	if err := h.service.Update(r.Context(), sub); err != nil {
		code, msg := mapDomainErrorToHTTP(err)
		respondWithError(w, code, msg)
		return
	}

	respondWithJSON(w, http.StatusOK, newSubscriptionResponse(sub))
}

// удалить подписку
func (h *SubscriptionHandler) DeleteSubscription(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid Subscription ID format")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		code, msg := mapDomainErrorToHTTP(err)
		respondWithError(w, code, msg)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// получить список подписок
func (h *SubscriptionHandler) ListSubscriptions(w http.ResponseWriter, r *http.Request) {
	var userID *uuid.UUID
	userIDStr := r.URL.Query().Get("user_id")

	if userIDStr != "" {
		parsedID, err := uuid.Parse(userIDStr)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid user_id format in query")
			return
		}
		userID = &parsedID
	}

	subscriptions, err := h.service.List(r.Context(), userID)
	if err != nil {
		code, msg := mapDomainErrorToHTTP(err)
		respondWithError(w, code, msg)
		return
	}

	var response []SubscriptionResponse
	for _, sub := range subscriptions {
		response = append(response, newSubscriptionResponse(sub))
	}

	respondWithJSON(w, http.StatusOK, response)
}

type TotalCostResponse struct {
	TotalCost int `json:"total_cost"`
}

// подсчитать суммарную стоимость подписок за период
func (h *SubscriptionHandler) CalculateTotalCost(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	userIDStr := query.Get("user_id")
	startMonthYear := query.Get("start_month_year")
	endMonthYear := query.Get("end_month_year")
	serviceName := query.Get("service_name")

	if userIDStr == "" || startMonthYear == "" || endMonthYear == "" {
		respondWithError(w, http.StatusBadRequest, "Missing required query parameters: user_id, start_month_year, end_month_year")
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid User ID format")
		return
	}

	totalCost, err := h.service.CalculateTotalCost(
		r.Context(),
		userID,
		serviceName,
		startMonthYear,
		endMonthYear,
	)

	if err != nil {
		code, msg := mapDomainErrorToHTTP(err)
		respondWithError(w, code, msg)
		return
	}

	respondWithJSON(w, http.StatusOK, TotalCostResponse{TotalCost: totalCost})
}
