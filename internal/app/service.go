package app

import (
	"context"

	"github.com/GoArmGo/subscription-aggregator/internal/domain"
	"github.com/google/uuid"
)

// Бизнес-логика
type SubscriptionService interface {
	Create(ctx context.Context, sub *domain.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error)
	Update(ctx context.Context, sub *domain.Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, userID *uuid.UUID) ([]*domain.Subscription, error)
	CalculateTotalCost(ctx context.Context, userID uuid.UUID, serviceName string, startMonthYear, endMonthYear string) (int, error)
}
