package main

import (
	"context"
	"database/sql"
	"errors"
	"github.com/rs/cors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"task-manager/backend-go/config"
	"task-manager/backend-go/db"
	"task-manager/backend-go/internal/auth"
	"task-manager/backend-go/internal/httpx"
	"task-manager/backend-go/internal/task"
	"task-manager/backend-go/internal/user"
	"time"
)

func routes(store *sql.DB, frontendURL string) *http.ServeMux {
	mux := http.NewServeMux()
	users := user.Handler{Service: user.NewService(store), FrontendURL: frontendURL}
	tasks := task.Handler{DB: store}
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if store.PingContext(ctx) != nil {
			httpx.Error(w, 503, "serverError")
			return
		}
		httpx.JSON(w, 200, map[string]string{"status": "ok"})
	})
	for path, handler := range map[string]http.HandlerFunc{
		"/login": users.Login, "/register": users.Register, "/forgot-password": users.ForgotPassword, "/reset-password": users.ResetPassword,
	} {
		mux.HandleFunc("POST /api"+path, handler)
		mux.HandleFunc("POST "+path, handler) // legacy clients
	}
	for pattern, handler := range map[string]http.HandlerFunc{
		"GET /api/tasks": tasks.List, "GET /api/tasks/{$}": tasks.List, "POST /api/tasks": tasks.Create,
		"POST /api/tasks/create": tasks.Create, "PUT /api/tasks/{id}": tasks.Update, "PUT /api/tasks/{id}/update": tasks.Update,
		"DELETE /api/tasks/{id}": tasks.Delete, "GET /api/user": users.Profile, "GET /api/user/{$}": users.Profile,
		"PUT /api/user": users.Update, "POST /api/user/update": users.Update,
	} {
		mux.HandleFunc(pattern, auth.AuthMiddleware(handler))
	}
	return mux
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	store, err := db.Connect(cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer store.Close()
	handler := cors.New(cors.Options{
		AllowedOrigins: cfg.AllowedOrigins,
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "Authorization"},
	}).Handler(routes(store, cfg.FrontendURL))
	server := &http.Server{Addr: cfg.Port, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 35 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			log.Print(err)
		}
	}()
	log.Printf("Task Manager API listening on %s", cfg.Port)
	if err = server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
