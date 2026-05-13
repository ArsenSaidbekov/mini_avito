package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	HttpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "notification_http_requests_total",
			Help: "Total number of HTTP requests to notification service",
		},
		[]string{"method", "path", "status"},
	)

	HttpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name: "notification_http_request_duration_seconds",
			Help: "HTTP request duration in seconds for notification service",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	ServiceStatus = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "notification_service_status",
			Help: "Current notification service status (1=up, 0=down)",
		},
	)
)

func init() {
	ServiceStatus.Set(1)
}