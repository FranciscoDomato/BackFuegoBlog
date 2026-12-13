package service

import (
	"errors"
	"fuego-blog/internal/models"
	"fuego-blog/internal/store"
	"strings"
	"time"
)

type PostService struct {
	store store.PostStore
	subs  store.SubscriptionStore
	mailer Mailer
}

// Mailer es una abstracción mínima para no acoplar a un proveedor concreto.
type Mailer interface {
	SendNewPostNotification(to []string, post *models.Post) error
}

func NewPostService(s store.PostStore, subs store.SubscriptionStore, m Mailer) *PostService {
	return &PostService{store: s, subs: subs, mailer: m}
}

func (s *PostService) GetAllAdmin() ([]*models.Post, error) {
	return s.store.GetAll()
}

func (s *PostService) GetPublished() ([]*models.Post, error) {
	return s.store.GetAllPublished()
}

func (s *PostService) GetPublishedBySlug(slug string) (*models.Post, error) {
	return s.store.GetPublishedBySlug(slug)
}

func (s *PostService) GetByID(id int) (*models.Post, error) {
	return s.store.GetByID(id)
}

// Create valida, normaliza el slug y crea el post.
// Si viene como published dispara notificación (idempotente por notified_at).
func (s *PostService) Create(p models.Post) (*models.Post, error) {
	if err := s.validate(&p); err != nil {
		return nil, err
	}

	// Unicidad de slug
	if existing, _ := s.store.GetBySlug(p.Slug); existing != nil {
		return nil, errors.New("ya existe un post con ese slug")
	}

	if p.Date.IsZero() {
		p.Date = time.Now().UTC()
	}
	if p.Status == "" {
		p.Status = models.StatusDraft
	}

	created, err := s.store.Create(&p)
	if err != nil {
		return nil, err
	}

	if created.Status == models.StatusPublished {
		_ = s.notifySubscribers(created)
	}
	return created, nil
}

func (s *PostService) Update(id int, p models.Post) (*models.Post, error) {
	if err := s.validate(&p); err != nil {
		return nil, err
	}

	// Si cambia el slug, verificar unicidad frente a otros
	if existing, _ := s.store.GetBySlug(p.Slug); existing != nil && existing.ID != id {
		return nil, errors.New("ya existe otro post con ese slug")
	}

	updated, err := s.store.Update(id, &p)
	if err != nil {
		return nil, err
	}
	return updated, nil
}

// Publish cambia el estado a published y notifica si corresponde.
func (s *PostService) Publish(id int) (*models.Post, error) {
	p, err := s.store.UpdateStatus(id, models.StatusPublished)
	if err != nil {
		return nil, err
	}
	if p.NotifiedAt == nil {
		_ = s.notifySubscribers(p)
	}
	return p, nil
}

func (s *PostService) Delete(id int) error {
	return s.store.Delete(id)
}

func (s *PostService) validate(p *models.Post) error {
	p.Title = strings.TrimSpace(p.Title)
	p.Slug = strings.TrimSpace(p.Slug)
	p.Author = strings.TrimSpace(p.Author)

	if p.Title == "" {
		return errors.New("el título es obligatorio")
	}
	if p.Slug == "" {
		return errors.New("el slug es obligatorio")
	}
	if strings.ContainsAny(p.Slug, " /?#") {
		return errors.New("el slug no puede contener espacios ni caracteres especiales")
	}
	if p.Status != "" && p.Status != models.StatusDraft && p.Status != models.StatusPublished {
		return errors.New("status inválido (draft|published)")
	}
	return nil
}

func (s *PostService) notifySubscribers(p *models.Post) error {
	subs, err := s.subs.GetAllActive()
	if err != nil || len(subs) == 0 {
		return err
	}
	emails := make([]string, 0, len(subs))
	for _, sub := range subs {
		emails = append(emails, sub.Email)
	}

	if s.mailer != nil {
		if err := s.mailer.SendNewPostNotification(emails, p); err != nil {
			return err
		}
	}

	// Marcamos notified_at para evitar duplicados
	return s.store.MarkNotified(p.ID, time.Now().UTC())
}