package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// интерфейс для работы с хранилищем подписок
type SubscriptionRepository interface {
	Create(ctx context.Context, sub *Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*Subscription, error)
	Update(ctx context.Context, sub *Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, userID *uuid.UUID) ([]*Subscription, error)

	// метод для расчета суммарной стоимости
	CalculateTotalCost(ctx context.Context, userID uuid.UUID, serviceName string, startDate, endDate time.Time) (int, error)
}
