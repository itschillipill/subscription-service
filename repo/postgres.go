package repo

import (
	"database/sql"
	"fmt"
	"strings"
	"subscription-service/model"

	_ "github.com/lib/pq"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type Repository struct {
	db *sqlx.DB
}

func NewRepository(databaseURL string) (*Repository, error) {
	db, err := sqlx.Connect("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return &Repository{db: db}, nil
}

func (r *Repository) Create(sub *model.Subscription) error {
	query := `
        INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date)
        VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING created_at, updated_at
    `

	return r.db.QueryRow(
		query,
		sub.ID, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate,
	).Scan(&sub.CreatedAt, &sub.UpdatedAt)
}

func (r *Repository) GetByID(id uuid.UUID) (*model.Subscription, error) {
	var sub model.Subscription

	query := `SELECT * FROM subscriptions WHERE id = $1`

	err := r.db.Get(&sub, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("subscription not found")
		}
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}

	return &sub, nil
}

func (r *Repository) Update(id uuid.UUID, updates *model.UpdateSubscriptionRequest) (*model.Subscription, error) {
	setClauses := []string{}
	args := []interface{}{}
	argIndex := 1

	if updates.ServiceName != nil {
		setClauses = append(setClauses, fmt.Sprintf("service_name = $%d", argIndex))
		args = append(args, *updates.ServiceName)
		argIndex++
	}

	if updates.Price != nil {
		setClauses = append(setClauses, fmt.Sprintf("price = $%d", argIndex))
		args = append(args, *updates.Price)
		argIndex++
	}

	if updates.StartDate != nil {
		setClauses = append(setClauses, fmt.Sprintf("start_date = $%d", argIndex))
		args = append(args, *updates.StartDate)
		argIndex++
	}

	if updates.EndDate != nil {
		setClauses = append(setClauses, fmt.Sprintf("end_date = $%d", argIndex))
		args = append(args, *updates.EndDate)
		argIndex++
	}

	if len(setClauses) == 0 {
		return r.GetByID(id)
	}

	setClauses = append(setClauses, "updated_at = CURRENT_TIMESTAMP")

	query := fmt.Sprintf(
		"UPDATE subscriptions SET %s WHERE id = $%d RETURNING *",
		strings.Join(setClauses, ", "),
		argIndex,
	)
	args = append(args, id)

	var sub model.Subscription
	err := r.db.Get(&sub, query, args...)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("subscription not found")
		}
		return nil, fmt.Errorf("failed to update subscription: %w", err)
	}

	return &sub, nil
}

func (r *Repository) Delete(id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete subscription: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("subscription not found")
	}

	return nil
}

func (r *Repository) List() ([]model.Subscription, error) {
	var subscriptions []model.Subscription

	query := `SELECT * FROM subscriptions ORDER BY created_at DESC`

	err := r.db.Select(&subscriptions, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list subscriptions: %w", err)
	}

	return subscriptions, nil
}

func (r *Repository) CalculateTotalCost(filter *model.CostFilter) (*model.TotalCost, error) {
	var totalCost model.TotalCost

	query := `
        SELECT COALESCE(SUM(price), 0) as total_cost
        FROM subscriptions
        WHERE start_date >= $1 AND start_date <= $2
    `

	args := []interface{}{filter.StartDate, filter.EndDate}
	argIndex := 3

	if filter.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argIndex)
		args = append(args, *filter.UserID)
		argIndex++
	}

	if filter.ServiceName != nil && *filter.ServiceName != "" {
		query += fmt.Sprintf(" AND service_name = $%d", argIndex)
		args = append(args, *filter.ServiceName)
		argIndex++
	}

	err := r.db.Get(&totalCost, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate total cost: %w", err)
	}

	return &totalCost, nil
}

func (r *Repository) Close() error {
	return r.db.Close()
}
