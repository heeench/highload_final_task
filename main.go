package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	_ "net/http/pprof"
	"os"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	// Prometheus метрики
	rpsCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"endpoint"},
	)

	latencyHistogram = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"endpoint"},
	)

	anomalyCounter = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "anomalies_detected_total",
			Help: "Total number of anomalies detected",
		},
	)

	anomalyRateGauge = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "anomaly_rate",
			Help: "Current anomaly rate",
		},
	)
)

func init() {
	prometheus.MustRegister(rpsCounter)
	prometheus.MustRegister(latencyHistogram)
	prometheus.MustRegister(anomalyCounter)
	prometheus.MustRegister(anomalyRateGauge)
}

// Metric представляет метрику от клиента
type Metric struct {
	Timestamp int64   `json:"timestamp"`
	CPU       float64 `json:"cpu"`
	RPS       float64 `json:"rps"`
}

// Analytics обрабатывает аналитику метрик
type Analytics struct {
	mu              sync.RWMutex
	windowSize      int
	metrics         []Metric
	mean            float64
	stdDev          float64
	anomalyCount    int
	totalProcessed  int
	redisClient     *redis.Client
}

// NewAnalytics создает новый экземпляр аналитики
func NewAnalytics(redisClient *redis.Client) *Analytics {
	return &Analytics{
		windowSize:  50,
		metrics:     make([]Metric, 0, 50),
		redisClient: redisClient,
	}
}

// AddMetric добавляет метрику и вычисляет аналитику
func (a *Analytics) AddMetric(ctx context.Context, metric Metric) {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Добавляем метрику в окно
	a.metrics = append(a.metrics, metric)
	if len(a.metrics) > a.windowSize {
		a.metrics = a.metrics[1:]
	}

	// Кэшируем в Redis (если доступен) - асинхронно, чтобы не блокировать
	if a.redisClient != nil {
		go func() {
			key := fmt.Sprintf("metric:%d", metric.Timestamp)
			data, _ := json.Marshal(metric)
			if err := a.redisClient.Set(context.Background(), key, data, time.Hour).Err(); err != nil {
				// Логируем ошибку, но не блокируем обработку метрики
				log.Printf("Redis set error: %v", err)
			}
		}()
	}

	// Вычисляем rolling average (используем RPS для прогноза)
	// Вычисляем статистику только если есть достаточно данных
	if len(a.metrics) >= 10 {
		var sum float64
		for _, m := range a.metrics {
			sum += m.RPS
		}
		a.mean = sum / float64(len(a.metrics))

		// Вычисляем стандартное отклонение для z-score
		var variance float64
		for _, m := range a.metrics {
			variance += (m.RPS - a.mean) * (m.RPS - a.mean)
		}
		variance = variance / float64(len(a.metrics))
		// Вычисляем квадратный корень для стандартного отклонения
		if variance > 0 {
			a.stdDev = math.Sqrt(variance)
		}

		// Проверяем аномалии с помощью z-score (threshold = 2)
		// Проверяем только если окно заполнено (для стабильности)
		if len(a.metrics) >= a.windowSize && a.stdDev > 0 {
			zScore := math.Abs((metric.RPS - a.mean) / a.stdDev)
			if zScore > 2 {
				a.anomalyCount++
				anomalyCounter.Inc()
			}
		}
	}

	a.totalProcessed++
	
	// Обновляем anomaly rate
	if a.totalProcessed > 0 {
		anomalyRate := float64(a.anomalyCount) / float64(a.totalProcessed)
		anomalyRateGauge.Set(anomalyRate)
	}
}

// GetPrediction возвращает прогноз (rolling average)
func (a *Analytics) GetPrediction() float64 {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.mean
}

// GetAnomalyRate возвращает текущий rate аномалий
func (a *Analytics) GetAnomalyRate() float64 {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.totalProcessed == 0 {
		return 0
	}
	return float64(a.anomalyCount) / float64(a.totalProcessed)
}

// GetStats возвращает статистику
func (a *Analytics) GetStats() map[string]interface{} {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return map[string]interface{}{
		"prediction":    a.mean,
		"anomaly_rate":  a.GetAnomalyRate(),
		"anomaly_count": a.anomalyCount,
		"total":         a.totalProcessed,
		"window_size":   len(a.metrics),
	}
}

type Server struct {
	analytics *Analytics
	router    *mux.Router
}

func NewServer(analytics *Analytics) *Server {
	s := &Server{
		analytics: analytics,
		router:    mux.NewRouter(),
	}
	s.setupRoutes()
	return s
}

func (s *Server) setupRoutes() {
	s.router.HandleFunc("/metrics", s.handleMetrics).Methods("POST")
	s.router.HandleFunc("/analyze", s.handleAnalyze).Methods("GET")
	s.router.Handle("/prometheus", promhttp.Handler())
	s.router.HandleFunc("/health", s.handleHealth).Methods("GET")
	// pprof уже доступен через net/http/pprof на /debug/pprof/*
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	defer func() {
		latencyHistogram.WithLabelValues("/metrics").Observe(time.Since(start).Seconds())
		rpsCounter.WithLabelValues("/metrics").Inc()
	}()

	var metric Metric
	if err := json.NewDecoder(r.Body).Decode(&metric); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Если timestamp не указан, используем текущее время
	if metric.Timestamp == 0 {
		metric.Timestamp = time.Now().Unix()
	}

	ctx := r.Context()
	s.analytics.AddMetric(ctx, metric)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "accepted"})
}

func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	defer func() {
		latencyHistogram.WithLabelValues("/analyze").Observe(time.Since(start).Seconds())
		rpsCounter.WithLabelValues("/analyze").Inc()
	}()

	stats := s.analytics.GetStats()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}

func main() {
	// Подключение к Redis
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: "",
		DB:       0,
	})

	ctx := context.Background()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Printf("Warning: Redis connection failed: %v", err)
		log.Println("Continuing without Redis caching...")
		redisClient = nil
	} else {
		log.Println("Connected to Redis")
	}

	analytics := NewAnalytics(redisClient)
	server := NewServer(analytics)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, server))
}

