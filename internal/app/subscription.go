package app

import (
	"context"
	"fmt"
	"time"

	"github.com/GoArmGo/subscription-aggregator/internal/domain"
	"github.com/google/uuid"
)

// реализация сервиса бизнес-логики
type SubscriptionServiceImpl struct {
	repo domain.SubscriptionRepository
}

func NewSubscriptionService(repo domain.SubscriptionRepository) *SubscriptionServiceImpl {
	return &SubscriptionServiceImpl{repo: repo}
}

// парсит дату MM-YYYY и устанавливает день как 1
func validateAndNormalizeDate(monthYear string) (time.Time, error) {
	t, err := time.Parse("01-2006", monthYear)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: invalid date format (expected MM-YYYY)", domain.ErrValidationFailed)
	}
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), nil
}

// реализует создание подписки с валидацией
func (s *SubscriptionServiceImpl) Create(ctx context.Context, sub *domain.Subscription) error {
	if sub.Price <= 0 || sub.ServiceName == "" {
		return fmt.Errorf("%w: price must be positive and service name cannot be empty", domain.ErrValidationFailed)
	}
	// валидация даты начала (должна быть 1-е число месяца)
	if sub.StartDate.Day() != 1 {
		return fmt.Errorf("%w: internal date error, StartDate must be 1st of the month", domain.ErrValidationFailed)
	}

	return s.repo.Create(ctx, sub)
}

// GetByID, Update, Delete, List - прокси-методы
func (s *SubscriptionServiceImpl) GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *SubscriptionServiceImpl) Update(ctx context.Context, sub *domain.Subscription) error {
	if sub.Price <= 0 || sub.ServiceName == "" {
		return fmt.Errorf("%w: price must be positive and service name cannot be empty", domain.ErrValidationFailed)
	}
	return s.repo.Update(ctx, sub)
}

func (s *SubscriptionServiceImpl) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *SubscriptionServiceImpl) List(ctx context.Context, userID *uuid.UUID) ([]*domain.Subscription, error) {
	return s.repo.List(ctx, userID)
}

// реализует бизнес-логику расчета
func (s *SubscriptionServiceImpl) CalculateTotalCost(ctx context.Context, userID uuid.UUID, serviceName string, startMonthYear, endMonthYear string) (int, error) {
	// 1. Парсинг и нормализация дат
	startDate, err := validateAndNormalizeDate(startMonthYear)
	if err != nil {
		return 0, err
	}
	endDate, err := validateAndNormalizeDate(endMonthYear)
	if err != nil {
		return 0, err
	}

	// сдвигаем endDate на 1 день вперед, чтобы включить весь последний месяц в интервал SQL
	endDate = endDate.AddDate(0, 1, 0)
	if startDate.After(endDate) || startDate.Equal(endDate) {
		return 0, domain.ErrInvalidPeriod
	}

	// вызов репозитория для выполнения агрегации
	total, err := s.repo.CalculateTotalCost(ctx, userID, serviceName, startDate, endDate)
	if err != nil {
		return 0, err
	}

	return total, nil
}
