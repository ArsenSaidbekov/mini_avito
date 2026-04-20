package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mini_avito/internal/handler"
	"mini_avito/internal/repository"
	"mini_avito/internal/service"
)

func main() {
	// --- Сборка зависимостей (Dependency Injection вручную) ---
	// Порядок: Repository → Service → Handler
	repo := repository.NewTestRepository()
	svc := service.NewTestService(repo)
	h := handler.NewHandler(svc)

	// --- Создание HTTP-сервера ---
	srv := &http.Server{
		Addr:    ":8080",
		Handler: h.InitRoutes(),
	}

	// --- Запуск сервера в отдельной горутине ---
	// Это позволяет main не блокироваться и ждать сигнала завершения.
	go func() {
		log.Println("Server started on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// --- Graceful Shutdown ---
	// Ждём сигнала SIGINT (Ctrl+C) или SIGTERM (от системы / Docker / k8s).
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit // Блокируемся до получения сигнала

	log.Println("Shutting down server...")

	// Даём серверу 5 секунд завершить текущие запросы.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Forced shutdown: %v", err)
	}

	log.Println("Server stopped gracefully.")
}
