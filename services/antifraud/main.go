package main

import (
	"encoding/json"
	"log"
	"math"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total HTTP requests",
		},
		[]string{"method", "endpoint", "status"},
	)
	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration",
			Buckets: []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1.0, 2.0},
		},
		[]string{"method", "endpoint"},
	)
)

func simulateCPU() time.Duration {
	start := time.Now()
	n := 500000 + rand.Intn(500000)
	for i := 0; i < n; i++ {
		_ = math.Sqrt(float64(i))
	}
	elapsed := time.Since(start)
	if rand.Float64() < 0.05 {
		time.Sleep(100 * time.Millisecond)
		elapsed += 100 * time.Millisecond
	}
	return elapsed
}

func handleCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	start := time.Now()
	var body struct {
		PaymentID string  `json:"paymentId"`
		Amount    float64 `json:"amount"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	simulateCPU()
	riskScore := rand.Float64() * 100
	ok := riskScore < 85

	duration := time.Since(start)
	httpRequestDuration.WithLabelValues(r.Method, "/check").Observe(duration.Seconds())
	httpRequestsTotal.WithLabelValues(r.Method, "/check", "200").Inc()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok":         ok,
		"riskScore":  riskScore,
		"durationMs": duration.Milliseconds(),
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy"}`))
}

func main() {
	http.HandleFunc("/check", handleCheck)
	http.HandleFunc("/health", handleHealth)
	http.Handle("/metrics", promhttp.Handler())

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("antifraud-service listening on :%s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
