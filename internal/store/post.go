package store

import (
	"database/sql"
	"fuego-blog/internal/models"
	"time"
)

type PostStore interface {
	GetAll() ([]*models.Post, error)
	GetAllPublished() ([]*models.Post, error)
	GetPublishedBySlug(slug string) (*models.Post, error)
	GetByID(id int) (*models.Post, error)
	GetBySlug(slug string) (*models.Post, error)
	Create(post *models.Post) (*models.Post, error)
	Update(id int, post *models.Post) (*models.Post, error)
	UpdateStatus(id int, status models.PostStatus) (*models.Post, error)
	MarkNotified(id int, t time.Time) error
	Delete(id int) error
}

type postStore struct {
	db *sql.DB
}

func NewPostStore(db *sql.DB) PostStore {
	return &postStore{db: db}
}

const postCols = `id, title, slug, date, author, excerpt, body, status, notified_at, created_at, updated_at`

func scanPost(s interface {
	Scan(dest ...interface{}) error
}) (*models.Post, error) {
	p := &models.Post{}
	var date, createdAt, updatedAt string
	var notifiedAt sql.NullString

	if err := s.Scan(&p.ID, &p.Title, &p.Slug, &date, &p.Author, &p.Excerpt,
		&p.Body, &p.Status, &notifiedAt, &createdAt, &updatedAt); err != nil {
		return nil, err
	}

	p.Date, _ = time.Parse(time.RFC3339, date)
	p.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	p.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
	if notifiedAt.Valid {
		t, _ := time.Parse(time.RFC3339, notifiedAt.String)
		p.NotifiedAt = &t
	}
	return p, nil
}

func (s *postStore) GetAll() ([]*models.Post, error) {
	q := `SELECT ` + postCols + ` FROM posts ORDER BY date DESC`
	rows, err := s.db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*models.Post
	for rows.Next() {
		p, err := scanPost(rows)
		if err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

func (s *postStore) GetAllPublished() ([]*models.Post, error) {
	q := `SELECT ` + postCols + ` FROM posts WHERE status = 'published' ORDER BY date DESC`
	rows, err := s.db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*models.Post
	for rows.Next() {
		p, err := scanPost(rows)
		if err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

func (s *postStore) GetPublishedBySlug(slug string) (*models.Post, error) {
	q := `SELECT ` + postCols + ` FROM posts WHERE slug = ? AND status = 'published'`
	return scanPost(s.db.QueryRow(q, slug))
}

func (s *postStore) GetByID(id int) (*models.Post, error) {
	q := `SELECT ` + postCols + ` FROM posts WHERE id = ?`
	return scanPost(s.db.QueryRow(q, id))
}

func (s *postStore) GetBySlug(slug string) (*models.Post, error) {
	q := `SELECT ` + postCols + ` FROM posts WHERE slug = ?`
	return scanPost(s.db.QueryRow(q, slug))
}

func (s *postStore) Create(p *models.Post) (*models.Post, error) {
	now := time.Now().UTC()
	q := `INSERT INTO posts (title, slug, date, author, excerpt, body, status, created_at, updated_at)
	      VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	res, err := s.db.Exec(q, p.Title, p.Slug, p.Date.Format(time.RFC3339), p.Author,
		p.Excerpt, p.Body, p.Status, now.Format(time.RFC3339), now.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetByID(int(id))
}

func (s *postStore) Update(id int, p *models.Post) (*models.Post, error) {
	now := time.Now().UTC()
	q := `UPDATE posts SET title=?, slug=?, date=?, author=?, excerpt=?, body=?, status=?, updated_at=? WHERE id=?`
	_, err := s.db.Exec(q, p.Title, p.Slug, p.Date.Format(time.RFC3339), p.Author,
		p.Excerpt, p.Body, p.Status, now.Format(time.RFC3339), id)
	if err != nil {
		return nil, err
	}
	return s.GetByID(id)
}

func (s *postStore) UpdateStatus(id int, status models.PostStatus) (*models.Post, error) {
	now := time.Now().UTC()
	q := `UPDATE posts SET status=?, updated_at=? WHERE id=?`
	if _, err := s.db.Exec(q, status, now.Format(time.RFC3339), id); err != nil {
		return nil, err
	}
	return s.GetByID(id)
}

func (s *postStore) MarkNotified(id int, t time.Time) error {
	q := `UPDATE posts SET notified_at = ? WHERE id = ?`
	_, err := s.db.Exec(q, t.Format(time.RFC3339), id)
	return err
}

func (s *postStore) Delete(id int) error {
	_, err := s.db.Exec(`DELETE FROM posts WHERE id = ?`, id)
	return err
}