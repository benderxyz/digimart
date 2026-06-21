package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type Metrics struct {
	HTTPRequestsTotal   *prometheus.CounterVec
	HTTPRequestDuration *prometheus.HistogramVec
	HTTPResponseSize    *prometheus.HistogramVec
	ActiveConnections   prometheus.Gauge

	OrderCreatedTotal   prometheus.Counter
	OrderConfirmedTotal prometheus.Counter
	OrderCancelledTotal prometheus.Counter

	WebhookScheduledTotal prometheus.Counter
	WebhookDeliveredTotal *prometheus.CounterVec
	WebhookFailedTotal    *prometheus.CounterVec
	WebhookRetryTotal     prometheus.Counter

	CircuitBreakerState *prometheus.GaugeVec

	DBQueryDuration *prometheus.HistogramVec
	DBQueryTotal    *prometheus.CounterVec

	CacheHits   *prometheus.CounterVec
	CacheMisses *prometheus.CounterVec
}

func NewMetrics() *Metrics {
	return &Metrics{
		HTTPRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "digimart_http_requests_total",
				Help: "Total number of HTTP requests",
			},
			[]string{"method", "path", "status"},
		),

		HTTPRequestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "digimart_http_request_duration_seconds",
				Help:    "HTTP request duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "path", "status"},
		),

		HTTPResponseSize: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "digimart_http_response_size_bytes",
				Help:    "HTTP response size in bytes",
				Buckets: prometheus.ExponentialBuckets(100, 10, 8),
			},
			[]string{"method", "path"},
		),

		ActiveConnections: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "digimart_active_connections",
				Help: "Number of active connections",
			},
		),

		OrderCreatedTotal: promauto.NewCounter(
			prometheus.CounterOpts{
				Name: "digimart_orders_created_total",
				Help: "Total number of orders created",
			},
		),

		OrderConfirmedTotal: promauto.NewCounter(
			prometheus.CounterOpts{
				Name: "digimart_orders_confirmed_total",
				Help: "Total number of orders confirmed",
			},
		),

		OrderCancelledTotal: promauto.NewCounter(
			prometheus.CounterOpts{
				Name: "digimart_orders_cancelled_total",
				Help: "Total number of orders cancelled",
			},
		),

		WebhookScheduledTotal: promauto.NewCounter(
			prometheus.CounterOpts{
				Name: "digimart_webhooks_scheduled_total",
				Help: "Total number of webhooks scheduled",
			},
		),

		WebhookDeliveredTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "digimart_webhooks_delivered_total",
				Help: "Total number of webhooks delivered successfully",
			},
			[]string{"event_type"},
		),

		WebhookFailedTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "digimart_webhooks_failed_total",
				Help: "Total number of webhooks failed",
			},
			[]string{"event_type", "reason"},
		),

		WebhookRetryTotal: promauto.NewCounter(
			prometheus.CounterOpts{
				Name: "digimart_webhooks_retry_total",
				Help: "Total number of webhook retries",
			},
		),

		CircuitBreakerState: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "digimart_circuit_breaker_state",
				Help: "Circuit breaker state (0=closed, 1=open, 2=half-open)",
			},
			[]string{"name"},
		),

		DBQueryDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "digimart_db_query_duration_seconds",
				Help:    "Database query duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"query", "status"},
		),

		DBQueryTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "digimart_db_query_total",
				Help: "Total number of database queries",
			},
			[]string{"query", "status"},
		),

		CacheHits: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "digimart_cache_hits_total",
				Help: "Total number of cache hits",
			},
			[]string{"cache_type"},
		),

		CacheMisses: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "digimart_cache_misses_total",
				Help: "Total number of cache misses",
			},
			[]string{"cache_type"},
		),
	}
}
