package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"ysc-talenthub/internal/app"
	"ysc-talenthub/internal/auth"
	"ysc-talenthub/internal/db"
	"ysc-talenthub/internal/handlers"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Printf("No .env file loaded: %v", err)
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		log.Fatal("Database connection url not found in environment")
	}

	ctx := context.Background()
	conn, err := pgxpool.New(ctx, dbUrl)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	if err := conn.Ping(ctx); err != nil {
		log.Fatal(err)
	}

	queries := db.New(conn)
	store := auth.NewPostgresSessionStore(queries)
	cookieSecure := true
	if value := os.Getenv("SESSION_COOKIE_SECURE"); value != "" {
		cookieSecure, err = strconv.ParseBool(value)
		if err != nil {
			log.Fatalf("Invalid SESSION_COOKIE_SECURE value: %v", err)
		}
	}
	cookieName := os.Getenv("SESSION_COOKIE_NAME")
	if cookieName == "" {
		cookieName = "session_id"
	}
	
	sessions, err := auth.NewSessionManagerWithCookieOptions(
		store,
		15*time.Minute,
		30*time.Minute,
		24*time.Hour,
		cookieName,
		cookieSecure,
	)
	if err != nil {
		log.Fatal(err)
	}
	application := &app.AppConfig{
		Logger:   logger,
		DB:       queries,
		Sessions: sessions,
	}

	h := &handlers.Handler{AppConfig: application}

	portString := os.Getenv("PORT")
	if portString == "" {
		log.Fatal("PORT is not found in the environment")
	}

	router := chi.NewRouter()
	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
		frontendURL = "http://localhost:3000"
	}
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{frontendURL},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	
	apiRouter := chi.NewRouter()
	apiRouter.Get("/health", h.HandlerReadiness)

	apiRouter.Group(func(r chi.Router) {
		r.Use(application.Sessions.Handle)
		r.Post("/create-users", h.CreateUser)
		r.Post("/login", h.UserLogin)
	})
	
	router.Mount("/api", apiRouter)


	srv := &http.Server{
		Handler: router,
		Addr:    ":" + portString,
	}
	h.Logger.Info("Server starting", "port", portString)

	err = srv.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
