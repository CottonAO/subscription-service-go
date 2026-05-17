package main

import (
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"subscription-service/internal/handlers"
	"subscription-service/internal/repository"
	"subscription-service/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	godotenv.Load()
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPass, dbName)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Error("db connection", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Error("db ping", "err", err)
		os.Exit(1)
	}

	repo := repository.NewSubscriptionRepo(db)
	svc := service.NewSubscriptionService(repo)
	h := handlers.NewSubscriptionHandler(svc, log)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Post("/subscriptions", h.Create)
	r.Get("/subscriptions/{id}", h.Get)
	r.Put("/subscriptions/{id}", h.Update)
	r.Delete("/subscriptions/{id}", h.Delete)
	r.Get("/subscriptions", h.List)
	r.Get("/subscriptions/aggregate", h.Aggregate)

	// Раздаём swagger.json
	r.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./docs/swagger.json")
	})

	// Swagger UI будет использовать наш swagger.json
	r.Get("/swagger/*", httpSwagger.Handler(httpSwagger.URL("/swagger.json")))

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}
	log.Info("starting server", "port", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Error("server failed", "err", err)
		os.Exit(1)
	}
}
