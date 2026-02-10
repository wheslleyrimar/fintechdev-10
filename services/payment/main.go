package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	antifraudBaseURL string
	ledgerBaseURL    string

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
			Help:    "HTTP request duration (composite: payment + antifraud + ledger)",
			Buckets: []float64{0.1, 0.25, 0.5, 1.0, 2.0, 3.0, 5.0},
		},
		[]string{"method", "endpoint"},
	)
)

func callAntifraud(ctx context.Context) error {
	body := map[string]interface{}{"paymentId": "pay-demo", "amount": 100.0}
	jsonBody, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, antifraudBaseURL+"/check", bytes.NewReader(jsonBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("antifraud returned %d", resp.StatusCode)
	}
	return nil
}

func callLedger(ctx context.Context) error {
	body := map[string]interface{}{"paymentId": "pay-demo", "amount": 100.0}
	jsonBody, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ledgerBaseURL+"/entries", bytes.NewReader(jsonBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ledger returned %d", resp.StatusCode)
	}
	return nil
}

func handlePayments(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var wg sync.WaitGroup
	var antifraudErr, ledgerErr error
	wg.Add(2)
	go func() {
		defer wg.Done()
		antifraudErr = callAntifraud(ctx)
	}()
	go func() {
		defer wg.Done()
		ledgerErr = callLedger(ctx)
	}()
	wg.Wait()

	status := "success"
	code := http.StatusOK
	if antifraudErr != nil || ledgerErr != nil {
		status = "error"
		code = http.StatusServiceUnavailable
	}

	duration := time.Since(start)
	httpRequestDuration.WithLabelValues(r.Method, "/payments").Observe(duration.Seconds())
	httpRequestsTotal.WithLabelValues(r.Method, "/payments", fmt.Sprintf("%d", code)).Inc()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"paymentId":   fmt.Sprintf("pay-%d", time.Now().UnixNano()),
		"status":      status,
		"durationMs":  duration.Milliseconds(),
		"processedAt": time.Now().Format(time.RFC3339),
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy"}`))
}

func main() {
	antifraudBaseURL = os.Getenv("ANTIFRAUD_SERVICE_URL")
	if antifraudBaseURL == "" {
		antifraudBaseURL = "http://antifraud-service:8080"
	}
	ledgerBaseURL = os.Getenv("LEDGER_SERVICE_URL")
	if ledgerBaseURL == "" {
		ledgerBaseURL = "http://ledger-service:8080"
	}

	http.HandleFunc("/payments", handlePayments)
	http.HandleFunc("/health", handleHealth)
	http.Handle("/metrics", promhttp.Handler())

	log.Printf("payment-service listening on :8080 (antifraud=%s ledger=%s)", antifraudBaseURL, ledgerBaseURL)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
