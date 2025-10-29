package domain

import (
	"time"

	"github.com/google/uuid"
)

// основная сущность подписки
type Subscription struct {
	ID          uuid.UUID
	ServiceName string
	Price       int
	UserID      uuid.UUID
	StartDate   time.Time
	EndDate     *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// создает новую запись подписки
func NewSubscription(serviceName string, price int, userID uuid.UUID, startDate time.Time) *Subscription {
	return &Subscription{
		ID:          uuid.New(),
		ServiceName: serviceName,
		Price:       price,
		UserID:      userID,
		StartDate:   startDate,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

// устанавливает дату окончания подписки
func (s *Subscription) SetEndDate(endDate *time.Time) {
	s.EndDate = endDate
	s.UpdatedAt = time.Now()
}
