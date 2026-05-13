package main

import (
    "context"
    "fmt"
    "log"
    "net/http"
    "os"
    "os/signal"
    "strconv"
    "strings"
    "syscall"
    "time"

    "notification_service/internal/handler"
    "notification_service/internal/kafka"
    "notification_service/internal/middleware"
    "notification_service/internal/repository"
    "notification_service/internal/service"

    "github.com/joho/godotenv"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

type Config struct {
    SMTPHost     string
    SMTPPort     int
    SMTPUsername string
    SMTPPassword string
    EmailFrom    string
    HTTPPort     int
    KafkaBrokers string
    KafkaTopic   string
    KafkaGroupID string
}

func main() {
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file")
    }

    cfg, err := loadConfig()
    if err != nil {
        log.Fatalf("configuration error: %v", err)
    }

    sender, err := repository.NewSMTPEmailSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword, cfg.EmailFrom)
    if err != nil {
        log.Fatalf("failed to create email sender: %v", err)
    }

    notificationService := service.NewNotificationService(sender)
    notificationHandler := handler.NewNotificationHandler(notificationService)

    kafkaBrokers := strings.Split(cfg.KafkaBrokers, ",")
    kafkaConsumer := kafka.NewConsumer(kafkaBrokers, cfg.KafkaTopic, cfg.KafkaGroupID, notificationService)

    consumerCtx, consumerCancel := context.WithCancel(context.Background())
    defer consumerCancel()

    go func() {
        if err := kafkaConsumer.Start(consumerCtx); err != nil && err != context.Canceled {
            log.Printf("Kafka consumer error: %v", err)
        }
    }()

    mux := http.NewServeMux()
    mux.HandleFunc("/notify/registration", notificationHandler.SendRegistrationEmail)
    mux.Handle("/metrics", promhttp.Handler())

    server := &http.Server{
        Addr:         fmt.Sprintf(":%d", cfg.HTTPPort),
        Handler:      middleware.MetricsMiddleware(mux),
        ReadTimeout:  10 * time.Second,
        WriteTimeout: 10 * time.Second,
        IdleTimeout:  30 * time.Second,
    }

    go func() {
        log.Printf("notification service started on http://localhost:%d", cfg.HTTPPort)
        if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("server error: %v", err)
        }
    }()

    stop := make(chan os.Signal, 1)
    signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
    <-stop

    log.Println("shutting down notification service...")
    consumerCancel()
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := server.Shutdown(ctx); err != nil {
        log.Fatalf("failed graceful shutdown: %v", err)
    }
}

func loadConfig() (*Config, error) {
    port := 8081
    if value, ok := os.LookupEnv("HTTP_PORT"); ok && value != "" {
        parsed, err := strconv.Atoi(value)
        if err != nil {
            return nil, fmt.Errorf("HTTP_PORT must be a number: %w", err)
        }
        port = parsed
    }

    smtpPort := 587
    if value, ok := os.LookupEnv("SMTP_PORT"); ok && value != "" {
        parsed, err := strconv.Atoi(value)
        if err != nil {
            return nil, fmt.Errorf("SMTP_PORT must be a number: %w", err)
        }
        smtpPort = parsed
    }

    cfg := &Config{
        SMTPHost:     os.Getenv("SMTP_HOST"),
        SMTPPort:     smtpPort,
        SMTPUsername: os.Getenv("SMTP_USERNAME"),
        SMTPPassword: os.Getenv("SMTP_PASSWORD"),
        EmailFrom:    os.Getenv("EMAIL_FROM"),
        HTTPPort:     port,
        KafkaBrokers: getEnv("KAFKA_BROKERS", "localhost:9092"),
        KafkaTopic:   getEnv("KAFKA_TOPIC", "user-events"),
        KafkaGroupID: getEnv("KAFKA_GROUP_ID", "notification-service"),
    }

    if cfg.SMTPHost == "" {
        return nil, fmt.Errorf("SMTP_HOST is required")
    }
    if cfg.EmailFrom == "" {
        return nil, fmt.Errorf("EMAIL_FROM is required")
    }
    return cfg, nil
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}
