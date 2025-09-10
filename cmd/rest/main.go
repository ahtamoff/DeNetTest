package main

import (
	"deNetTest/internal/handlers"
	"deNetTest/internal/model"
	"log/slog"
	"net/http"
	"os"

	"deNetTest/internal/logger"
	"deNetTest/internal/middleware"
	"deNetTest/internal/repository"
	"deNetTest/internal/service"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "INFO"
	}
	logg := logger.NewLogger(logLevel)

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		logg.Error("DATABASE_URL not set")
		os.Exit(1)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logg.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}

	if err := db.AutoMigrate(&model.User{}); err != nil {
		logg.Error("Migration failed", "error", err)
		os.Exit(1)
	}

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /users/{id}/status", middleware.AuthMiddleware(userHandler.GetUserStatus))
	mux.HandleFunc("GET /users/leaderboard", middleware.AuthMiddleware(userHandler.GetLeaderboard))
	mux.HandleFunc("POST /users/{id}/task/complete", middleware.AuthMiddleware(userHandler.CompleteTask))
	mux.HandleFunc("POST /users/{id}/referrer", middleware.AuthMiddleware(userHandler.SetReferrer))

	loggedMux := loggingMiddleware(logg)(mux)

	logg.Info("Server starting", "port", port)
	if err := http.ListenAndServe(":"+port, loggedMux); err != nil {
		logg.Error("Server failed", "error", err)
	}
}

func loggingMiddleware(logg *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			logg.Info("Request received",
				"method", r.Method,
				"path", r.URL.Path,
				"remote", r.RemoteAddr,
			)
			next.ServeHTTP(w, r)
		})
	}
}
