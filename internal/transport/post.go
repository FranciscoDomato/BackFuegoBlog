package transport

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"fuego-blog/internal/models"
	"fuego-blog/internal/service"
)

type PostHandler struct {
	service *service.PostService
}

func NewPostHandler(s *service.PostService) *PostHandler {
	return &PostHandler{service: s}
}

// ---------- Públicos ----------

// HandlePosts: GET /posts
func (h *PostHandler) HandlePosts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no disponible", http.StatusMethodNotAllowed)
		return
	}
	posts, err := h.service.GetPublished()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

// HandlePostBySlug: GET /posts/{slug}
func (h *PostHandler) HandlePostBySlug(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no disponible", http.StatusMethodNotAllowed)
		return
	}

	slug := strings.TrimPrefix(r.URL.Path, "/posts/")
	slug = strings.TrimSuffix(slug, "/")
	if slug == "" {
		http.Error(w, "slug no proporcionado", http.StatusBadRequest)
		return
	}

	post, err := h.service.GetPublishedBySlug(slug)
	if err != nil {
		http.Error(w, "post no encontrado", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(post)
}

// ---------- Admin ----------

// HandleAdminGetAll: GET /admin/posts
func (h *PostHandler) HandleAdminGetAll(w http.ResponseWriter, r *http.Request) {
	posts, err := h.service.GetAllAdmin()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

// HandleAdminPosts: POST /admin/posts  (crear)
func (h *PostHandler) HandleAdminPosts(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var post models.Post
		if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		created, err := h.service.Create(post)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(created)

	default:
		http.Error(w, "Método no disponible", http.StatusMethodNotAllowed)
	}
}

// HandleAdminPostByID: PUT/PATCH/DELETE /admin/posts/{id}
// También maneja /admin/posts/{id}/publish con prefijo distinto (ver main).
func (h *PostHandler) HandleAdminPostByID(w http.ResponseWriter, r *http.Request) {
	raw := strings.TrimPrefix(r.URL.Path, "/admin/posts/")
	raw = strings.TrimSuffix(raw, "/")

	// Soporta /{id} y /{id}/publish
	parts := strings.Split(raw, "/")
	if len(parts) == 0 {
		http.Error(w, "ID no proporcionado", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(parts[0])
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	isPublish := len(parts) == 2 && parts[1] == "publish"

	switch {
	case isPublish && r.Method == http.MethodPatch:
		post, err := h.service.Publish(id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(post)

	case r.Method == http.MethodPut || r.Method == http.MethodPatch:
		var post models.Post
		if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		updated, err := h.service.Update(id, post)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(updated)

	case r.Method == http.MethodDelete:
		if err := h.service.Delete(id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "Método no disponible", http.StatusMethodNotAllowed)
	}
}