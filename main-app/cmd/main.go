package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"mini_avito/internal/handler"
	"mini_avito/internal/kafka"
	"mini_avito/internal/middleware"
	"mini_avito/internal/repository"
	"mini_avito/internal/service"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file")
	}

	dbConfig := DatabaseConfig{
		Host:     getEnv("DB_HOST", "postgres"),
		Port:     getEnv("DB_PORT", "5432"),
		User:     getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", ""),
		DBName:   getEnv("DB_NAME", "postgres"),
	}

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbConfig.Host, dbConfig.Port, dbConfig.User,
		dbConfig.Password, dbConfig.DBName,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("❌ Database ping failed: %v", err)
	}

	// Инициализируем Kafka producer
	kafkaBrokers := strings.Split(getEnv("KAFKA_BROKERS", "localhost:9092"), ",")
	kafkaTopic := getEnv("KAFKA_TOPIC", "user-events")

	kafkaProducer, err := kafka.NewProducer(kafkaBrokers, kafkaTopic)
	if err != nil {
		log.Fatalf("Failed to create Kafka producer: %v", err)
	}

	// Инициализируем репозитории и сервисы
	testRepo := repository.NewTestRepository()
	postgresRepo := repository.NewPostgresRepository(db)

	jwtSecret := getEnv("JWT_SECRET", "change-me-in-production")
	jwtTTL := 24 * time.Hour

	testService := service.NewTestService(testRepo)
	databaseService := service.NewDataBaseService(postgresRepo)
	authService := service.NewAuthService(postgresRepo, jwtSecret, jwtTTL, kafkaProducer)
	orderService := service.NewOrderService(postgresRepo)

	// Инициализируем хендлеры
	testHandler := handler.NewTestHandler(testService)
	databaseHandler := handler.NewDataBaseHandler(databaseService)
	authHandler := handler.NewAuthHandler(authService)
	orderHandler := handler.NewOrderHandler(orderService)
	mainHandler := handler.NewHandler(testHandler, databaseHandler, authHandler, orderHandler, jwtSecret)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: middleware.MetricsMiddleware(mainHandler.InitRoutes()),
	}

	go func() {
		log.Println("Server started on http://localhost:8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctxShutDown, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()

	if err := srv.Shutdown(ctxShutDown); err != nil {
		log.Fatalf("Forced shutdown: %v", err)
	}

	log.Println("Server stopped gracefully.")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
