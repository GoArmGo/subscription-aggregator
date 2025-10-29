package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/GoArmGo/subscription-aggregator/internal/domain"
	"github.com/GoArmGo/subscription-aggregator/internal/infrastructure/config"
	"github.com/google/uuid"
)

// реализация репозитория для PostgreSQL
type SubscriptionRepository struct {
	db *sql.DB
}

func NewSubscriptionRepository(db *sql.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func ConnectDB(cfg config.DatabaseConfig) (*sql.DB, error) {
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err = db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

// сканирует строку БД в доменную сущность
func mapRowToSubscription(row *sql.Row) (*domain.Subscription, error) {
	var sub domain.Subscription
	var endDate sql.NullTime

	err := row.Scan(
		&sub.ID,
		&sub.ServiceName,
		&sub.Price,
		&sub.UserID,
		&sub.StartDate,
		&endDate,
		&sub.CreatedAt,
		&sub.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	if endDate.Valid {
		sub.EndDate = &endDate.Time
	} else {
		sub.EndDate = nil
	}

	return &sub, nil
}

// CREATE
func (r *SubscriptionRepository) Create(ctx context.Context, sub *domain.Subscription) error {
	query := `
		INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := r.db.ExecContext(ctx, query,
		sub.ID, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate, sub.CreatedAt, sub.UpdatedAt)

	if err != nil {
		return fmt.Errorf("repository: failed to create subscription: %w", err)
	}
	return nil
}

func (r *SubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions WHERE id = $1`

	row := r.db.QueryRowContext(ctx, query, id)
	return mapRowToSubscription(row)
}

func (r *SubscriptionRepository) Update(ctx context.Context, sub *domain.Subscription) error {
	query := `
		UPDATE subscriptions
		SET service_name = $2, price = $3, end_date = $4, updated_at = $5
		WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, sub.ID, sub.ServiceName, sub.Price, sub.EndDate, time.Now())
	if err != nil {
		return fmt.Errorf("repository: failed to update subscription: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("repository: failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("repository: failed to delete subscription: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("repository: failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *SubscriptionRepository) List(ctx context.Context, userID *uuid.UUID) ([]*domain.Subscription, error) {
	baseQuery := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions`

	var args []interface{}
	var finalQuery string

	if userID != nil && *userID != uuid.Nil {
		finalQuery = baseQuery + " WHERE user_id = $1 ORDER BY start_date DESC"
		args = append(args, *userID)
	} else {
		finalQuery = baseQuery + " ORDER BY start_date DESC"
	}

	rows, err := r.db.QueryContext(ctx, finalQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("repository: failed to list subscriptions: %w", err)
	}
	defer rows.Close()

	var subscriptions []*domain.Subscription
	for rows.Next() {
		var sub domain.Subscription
		var endDate sql.NullTime

		err := rows.Scan(
			&sub.ID,
			&sub.ServiceName,
			&sub.Price,
			&sub.UserID,
			&sub.StartDate,
			&endDate,
			&sub.CreatedAt,
			&sub.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("repository: failed to scan row: %w", err)
		}
		if endDate.Valid {
			sub.EndDate = &endDate.Time
		} else {
			sub.EndDate = nil
		}
		subscriptions = append(subscriptions, &sub)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: rows error: %w", err)
	}

	return subscriptions, nil
}

// агрегация стоимости
func (r *SubscriptionRepository) CalculateTotalCost(ctx context.Context, userID uuid.UUID, serviceName string, startDate, endDate time.Time) (int, error) {
	query := `
		SELECT SUM(price)
		FROM subscriptions
		WHERE user_id = $1
		  AND start_date < $3 -- Подписка началась до конца периода
		  AND (end_date IS NULL OR end_date > $2) -- Подписка еще не закончилась или закончится после начала периода
	`

	args := []interface{}{userID, startDate, endDate}

	if serviceName != "" {
		query += " AND service_name = $4"
		args = append(args, serviceName)
	}

	var total sql.NullInt64
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&total)

	if err != nil {
		return 0, fmt.Errorf("repository: failed to calculate total cost: %w", err)
	}

	if total.Valid {
		return int(total.Int64), nil
	}
	return 0, nil
}
