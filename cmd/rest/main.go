package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"

	"go-user-service/internal/config/envs"
	"go-user-service/internal/handler"
	"go-user-service/internal/logger"
	"go-user-service/internal/middleware"
	"go-user-service/internal/repository"
	"go-user-service/internal/service"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Загружаем переменные окружения (в реальности — через os.Getenv, .env обрабатывается в docker-compose)
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "INFO"
	}
	logg := logger.NewLogger(logLevel)

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		logg.Error("DATABASE_URL не задан")
		os.Exit(1)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logg.Error("Не удалось подключиться к базе данных", "error", err)
		os.Exit(1)
	}

	// Миграция
	if err := db.AutoMigrate(&model.User{}); err != nil {
		logg.Error("Миграция не удалась", "error", err)
		os.Exit(1)
	}

	// Инициализация слоёв
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	// Маршрутизация (net/http)
	mux := http.NewServeMux()

	// Роуты с PathValue (работает с Go 1.22+)
	mux.HandleFunc("GET /users/{id}/status", userHandler.GetUserStatus)
	mux.HandleFunc("GET /users/leaderboard", userHandler.GetLeaderboard)
	mux.HandleFunc("POST /users/{id}/task/complete", middleware.AuthMiddleware(userHandler.CompleteTask))
	mux.HandleFunc("POST /users/{id}/referrer", middleware.AuthMiddleware(userHandler.SetReferrer))

	// Обёртка для логирования
	loggedMux := loggingMiddleware(logg)(mux)

	logg.Info("Сервер запущен", "port", port)
	if err := http.ListenAndServe(":"+port, loggedMux); err != nil {
		logg.Error("Сервер завершился с ошибкой", "error", err)
	}
}

func loggingMiddleware(logg *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			logg.Info("Запрос получен",
				"method", r.Method,
				"path", r.URL.Path,
				"remote", r.RemoteAddr,
			)
			next.ServeHTTP(w, r)
		})
	}
}
