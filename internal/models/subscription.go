package models

import "time"

type SubscriptionStatus string

const (
	SubPending  SubscriptionStatus = "pending"
	SubActive   SubscriptionStatus = "active"
	SubUnsubbed SubscriptionStatus = "unsubscribed"
)

type Subscription struct {
	ID        int                `json:"id"`
	Email     string             `json:"email"`
	Status    SubscriptionStatus `json:"status"`
	Token     string             `json:"token"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
}