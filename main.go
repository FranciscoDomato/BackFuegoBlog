package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"fuego-blog/internal/middleware"
	"fuego-blog/internal/service"
	"fuego-blog/internal/store"
	"fuego-blog/internal/transport"

	"github.com/joho/godotenv"
	_ "modernc.org/sqlite"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  No se encontró archivo .env, usando variables del sistema")
	}

	apiKey := os.Getenv("BLOG_ADMIN_API_KEY")
	if apiKey == "" {
		log.Fatal("❌ BLOG_ADMIN_API_KEY no está definida en el .env")
	}

	baseURL := os.Getenv("BLOG_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080" // Fallback por si no está
	}

	rawOrigins := os.Getenv("CORS_ALLOWED_ORIGINS")
	var allowedOrigins []string
	if rawOrigins != "" {
		allowedOrigins = strings.Split(rawOrigins, ",")
	}

	db, err := sql.Open("sqlite", "./blog.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	createTables(db)

	// ---------- INICIALIZAR STORES ----------
	postStore := store.NewPostStore(db)
	subStore := store.NewSubscriptionStore(db)

	// ---------- INICIALIZAR SERVICES ----------
	// mailer nil por ahora: el servicio no manda correo pero sí marca notified_at.
	postService := service.NewPostService(postStore, subStore, nil)
	subService := service.NewSubscriptionService(subStore)

	// ---------- INICIALIZAR HANDLERS ----------
	postHandler := transport.NewPostHandler(postService)
	subHandler := transport.NewSubscriptionHandler(subService)

	// ---------- RUTAS PÚBLICAS ----------
	http.HandleFunc("/posts", postHandler.HandlePosts)
	http.HandleFunc("/posts/", postHandler.HandlePostBySlug)

	http.HandleFunc("/subscriptions", subHandler.HandleSubscribe)
	http.HandleFunc("/subscriptions/confirm", subHandler.HandleConfirm)
	http.HandleFunc("/subscriptions/unsubscribe", subHandler.HandleUnsubscribe)
	http.HandleFunc("/subscriptions/", subHandler.HandleUnsubscribeByToken)

	// ---------- RUTAS ADMIN (API KEY) ----------
	http.HandleFunc("/admin/posts", middleware.APIKeyMiddleware(apiKey, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			postHandler.HandleAdminGetAll(w, r)
		} else {
			postHandler.HandleAdminPosts(w, r)
		}
	}))
	http.HandleFunc("/admin/posts/", middleware.APIKeyMiddleware(apiKey, postHandler.HandleAdminPostByID))

	fmt.Printf("🚀 Servidor ejecutándose en %s\n", baseURL)
	fmt.Println("\n📋 Endpoints disponibles:")
	fmt.Println("\n 🔓 PÚBLICOS:")
	fmt.Println("  GET    /posts")
	fmt.Println("  GET    /posts/{slug}")
	fmt.Println("  POST   /subscriptions")
	fmt.Println("  GET    /subscriptions/confirm?token=...")
	fmt.Println("  GET    /subscriptions/unsubscribe?token=...")
	fmt.Println("  DELETE /subscriptions/{token}")
	fmt.Println("\n 🔒 ADMIN (header X-API-Key: <BLOG_ADMIN_API_KEY>):")
	fmt.Println("  GET    /admin/posts")
	fmt.Println("  POST   /admin/posts")
	fmt.Println("  PUT    /admin/posts/{id}")
	fmt.Println("  PATCH  /admin/posts/{id}")
	fmt.Println("  PATCH  /admin/posts/{id}/publish")
	fmt.Println("  DELETE /admin/posts/{id}")

	log.Fatal(http.ListenAndServe(":8080", middleware.CORSMiddleware(allowedOrigins, func(w http.ResponseWriter, r *http.Request) {
		http.DefaultServeMux.ServeHTTP(w, r)
	}))) 
}

func createTables(db *sql.DB) {
	posts := `
	CREATE TABLE IF NOT EXISTS posts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		slug TEXT NOT NULL UNIQUE,
		date TEXT NOT NULL,
		author TEXT NOT NULL DEFAULT '',
		excerpt TEXT NOT NULL DEFAULT '',
		body TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'draft',
		notified_at TEXT,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);`

	subs := `
	CREATE TABLE IF NOT EXISTS subscriptions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		status TEXT NOT NULL DEFAULT 'pending',
		token TEXT NOT NULL UNIQUE,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);`

	for name, q := range map[string]string{"posts": posts, "subscriptions": subs} {
		if _, err := db.Exec(q); err != nil {
			log.Fatalf("Error creando tabla %s: %v", name, err)
		}
		fmt.Printf("✅ Tabla %s creada/verificada\n", name)
	}
}