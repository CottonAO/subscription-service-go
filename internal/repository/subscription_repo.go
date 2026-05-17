package repository

import (
	"database/sql"
	"subscription-service/internal/models"
	"time"

	"github.com/google/uuid"
)

type SubscriptionRepo struct {
	db *sql.DB
}

func NewSubscriptionRepo(db *sql.DB) *SubscriptionRepo {
	return &SubscriptionRepo{db: db}
}

func (r *SubscriptionRepo) Create(sub *models.Subscription) error {
	query := `INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date) VALUES ($1, $2, $3, $4, $5) RETURNING id`
	return r.db.QueryRow(query, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate).Scan(&sub.ID)
}

func (r *SubscriptionRepo) GetByID(id uuid.UUID) (*models.Subscription, error) {
	var sub models.Subscription
	query := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE id=$1`
	err := r.db.QueryRow(query, id).Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &sub.EndDate)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &sub, err
}

func (r *SubscriptionRepo) Update(sub *models.Subscription) error {
	query := `UPDATE subscriptions SET service_name=$1, price=$2, user_id=$3, start_date=$4, end_date=$5 WHERE id=$6`
	_, err := r.db.Exec(query, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate, sub.ID)
	return err
}

func (r *SubscriptionRepo) Delete(id uuid.UUID) error {
	_, err := r.db.Exec(`DELETE FROM subscriptions WHERE id=$1`, id)
	return err
}

func (r *SubscriptionRepo) List(limit, offset int) ([]models.Subscription, error) {
	rows, err := r.db.Query(`SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions ORDER BY start_date LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var subs []models.Subscription
	for rows.Next() {
		var s models.Subscription
		if err := rows.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &s.EndDate); err != nil {
			return nil, err
		}
		subs = append(subs, s)
	}
	return subs, nil
}

func (r *SubscriptionRepo) AggregateByPeriod(startDate, endDate time.Time, userID *uuid.UUID, serviceName *string) (int, error) {
	query := `SELECT COALESCE(SUM(price), 0) FROM subscriptions WHERE start_date >= $1 AND start_date <= $2`
	args := []interface{}{startDate, endDate}
	idx := 3
	if userID != nil {
		query += ` AND user_id = $` + string(rune('0'+idx))
		args = append(args, *userID)
		idx++
	}
	if serviceName != nil && *serviceName != "" {
		query += ` AND service_name = $` + string(rune('0'+idx))
		args = append(args, *serviceName)
	}
	var total int
	err := r.db.QueryRow(query, args...).Scan(&total)
	return total, err
}
