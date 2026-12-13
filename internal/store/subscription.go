package store

import (
	"database/sql"
	"fuego-blog/internal/models"
	"time"
)

type SubscriptionStore interface {
	GetAllActive() ([]*models.Subscription, error)
	GetByEmail(email string) (*models.Subscription, error)
	GetByToken(token string) (*models.Subscription, error)
	Create(sub *models.Subscription) (*models.Subscription, error)
	UpdateStatus(id int, status models.SubscriptionStatus) error
}

type subscriptionStore struct {
	db *sql.DB
}

func NewSubscriptionStore(db *sql.DB) SubscriptionStore {
	return &subscriptionStore{db: db}
}

func scanSub(s interface {
	Scan(dest ...interface{}) error
}) (*models.Subscription, error) {
	sub := &models.Subscription{}
	var createdAt, updatedAt string
	if err := s.Scan(&sub.ID, &sub.Email, &sub.Status, &sub.Token, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	sub.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	sub.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
	return sub, nil
}

func (s *subscriptionStore) GetAllActive() ([]*models.Subscription, error) {
	rows, err := s.db.Query(`SELECT id, email, status, token, created_at, updated_at
	                         FROM subscriptions WHERE status = 'active'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []*models.Subscription
	for rows.Next() {
		sub, err := scanSub(rows)
		if err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}
	return subs, rows.Err()
}

func (s *subscriptionStore) GetByEmail(email string) (*models.Subscription, error) {
	q := `SELECT id, email, status, token, created_at, updated_at FROM subscriptions WHERE email = ?`
	return scanSub(s.db.QueryRow(q, email))
}

func (s *subscriptionStore) GetByToken(token string) (*models.Subscription, error) {
	q := `SELECT id, email, status, token, created_at, updated_at FROM subscriptions WHERE token = ?`
	return scanSub(s.db.QueryRow(q, token))
}

func (s *subscriptionStore) Create(sub *models.Subscription) (*models.Subscription, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(
		`INSERT INTO subscriptions (email, status, token, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		sub.Email, sub.Status, sub.Token, now, now,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	sub.ID = int(id)
	return sub, nil
}

func (s *subscriptionStore) UpdateStatus(id int, status models.SubscriptionStatus) error {
	_, err := s.db.Exec(`UPDATE subscriptions SET status = ?, updated_at = ? WHERE id = ?`,
		status, time.Now().UTC().Format(time.RFC3339), id)
	return err
}