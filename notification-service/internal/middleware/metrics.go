package middleware

import (
	"log"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"notification_service/internal/metrics"
)

func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Обертка для захвата status code
		wrappedWriter := &statusWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// Вызов основного обработчика
		next.ServeHTTP(wrappedWriter, r)

		// Запись метрики после обработки запроса
		duration := time.Since(start).Seconds()
		path := normalizePath(r.URL.Path)

		// Обновляем счетчик запросов
		metrics.HttpRequestsTotal.WithLabelValues(r.Method, path, strconv.Itoa(wrappedWriter.statusCode)).Inc()

		// Обновляем гистограмму длительности
		metrics.HttpRequestDuration.WithLabelValues(r.Method, path).Observe(duration)

		log.Printf("Notification Request: %s %s, status: %d, duration: %.4f seconds", r.Method, path, wrappedWriter.statusCode, duration)
	})
}

// Вспомогательная структура для перехвата статус-кода
type statusWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *statusWriter) WriteHeader(statusCode int) {
	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

// normalizePath нормализует путь для избежания высокой кардинальности
func normalizePath(path string) string {
	// Заменяем числовые ID на {id}
	re := regexp.MustCompile(`/\d+`)
	return re.ReplaceAllString(path, "/{id}")
}