package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fuego-blog/internal/models"
	"fuego-blog/internal/store"
	"net/mail"
	"strings"
)

type SubscriptionService struct {
	store store.SubscriptionStore
}

func NewSubscriptionService(s store.SubscriptionStore) *SubscriptionService {
	return &SubscriptionService{store: s}
}

func (s *SubscriptionService) Subscribe(email string) (*models.Subscription, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, errors.New("email inválido")
	}

	if existing, _ := s.store.GetByEmail(email); existing != nil {
		switch existing.Status {
		case models.SubActive:
			return nil, errors.New("este email ya está suscripto")
		case models.SubPending:
			return nil, errors.New("ya existe una suscripción pendiente, revisá tu correo")
		case models.SubUnsubbed:
			// reactivamos
			if err := s.store.UpdateStatus(existing.ID, models.SubPending); err != nil {
				return nil, err
			}
			existing.Status = models.SubPending
			return existing, nil
		}
	}

	token, err := newToken()
	if err != nil {
		return nil, err
	}

	return s.store.Create(&models.Subscription{
		Email:  email,
		Status: models.SubPending, // en producción: enviar mail con token para confirmar
		Token:  token,
	})
}

// Confirm activa la suscripción a partir del token.
func (s *SubscriptionService) Confirm(token string) (*models.Subscription, error) {
	sub, err := s.store.GetByToken(token)
	if err != nil {
		return nil, errors.New("token inválido")
	}
	if err := s.store.UpdateStatus(sub.ID, models.SubActive); err != nil {
		return nil, err
	}
	sub.Status = models.SubActive
	return sub, nil
}

// Unsubscribe da de baja por token (link en el mail).
func (s *SubscriptionService) Unsubscribe(token string) error {
	sub, err := s.store.GetByToken(token)
	if err != nil {
		return errors.New("token inválido")
	}
	return s.store.UpdateStatus(sub.ID, models.SubUnsubbed)
}

func newToken() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}