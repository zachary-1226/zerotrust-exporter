package collector

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/VictoriaMetrics/metrics"
	"zerotrust-exporter/internal/appmetrics"
	"zerotrust-exporter/internal/config"
	"zerotrust-exporter/internal/devices"
	"zerotrust-exporter/internal/dex"
	"zerotrust-exporter/internal/tunnels"
	"zerotrust-exporter/internal/users"
)

// Register metrics handler
func RegisterHandler() {
	http.HandleFunc("/metrics", MetricsHandler)
}

// StartServer starts the HTTP server
func StartServer(addr string) {
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// metricsHandler handles the /metrics endpoint
func MetricsHandler(w http.ResponseWriter, req *http.Request) {
	if config.ApiKey == "mock" || config.ApiKey == "" {
		metrics.GetOrCreateGauge(`zerotrust_devices_up{device_id="mock_id", device_name="mock_device", user_email="test@example.com", colo="mock_colo", mode="mock_mode", platform="mock_platform", version="1.0"}`, func() float64 { return 1 })
		metrics.GetOrCreateGauge(`zerotrust_users_up{gateway_seat="true", access_seat="true", user_id="mock_user_id", user_email="test@example.com"}`, func() float64 { return 1 })
		metrics.GetOrCreateGauge(`zerotrust_tunnels_up{id="mock_tunnel_id", name="mock_tunnel"}`, func() float64 { return 1 })
		metrics.GetOrCreateGauge(`zerotrust_traceroute_rtt{test_id="mock_test_id", test_name="mock_test", host="mock_host"}`, func() float64 { return 10.5 })

		metrics.WritePrometheus(w, true)
		return
	}

	// Start timer for scrape duration
	startTime := time.Now()
	// create a channel between device metrics and user metrics
	deviceMetricsChan := make(chan map[string]devices.DeviceStatus)

	// Create a wait group to wait for all goroutines to complete
	var wg sync.WaitGroup
	wg.Add(4)

	// GO Collect device metrics
	go func() {
		defer wg.Done()
		if config.EnableDevices {
			log.Println("Collecting device metrics...")
			deviceMetrics := devices.CollectDeviceMetrics()
			deviceMetricsChan <- deviceMetrics
			close(deviceMetricsChan)
		} else {
			close(deviceMetricsChan)
		}
	}()

	// GO Collect user metrics
	go func() {
		defer wg.Done()
		if config.EnableUsers {
			log.Println("Waiting for device metrics...")
			deviceMetrics, ok := <-deviceMetricsChan
			if ok {
				users.CollectUserMetrics(deviceMetrics)
			} else {
				log.Println("Failed to read device metrics from channel.")
			}
		}
	}()

	// GO Collect tunnel metrics
	go func() {
		defer wg.Done()
		if config.EnableTunnels {
			log.Println("Collecting tunnel metrics...")
			tunnels.CollectTunnelMetrics()
		}
	}()

	// Go Collect dex metrics
	go func() {
		defer wg.Done()
		if config.EnableDex {
			log.Println("Collecting dex metrics...")
			dex.CollectDexMetrics(context.TODO(), config.AccountID)
		}
	}()

	// Wait for all metrics collection to complete
	log.Println("Waiting for all metrics collection to complete...")
	wg.Wait()
	log.Println("All metrics collection completed.")

	// Update scrape duration metric
	appmetrics.ScrapeDuration.UpdateDuration(startTime)
	// Write metrics to the response
	metrics.WritePrometheus(w, true)

	// Print debug information if enabled
	if config.Debug {
		log.Printf("Scrape completed in %v", time.Since(startTime))
		log.Printf("API calls made: %d", appmetrics.ApiCallCounter.Get())
		log.Printf("API errors encountered: %d", appmetrics.ApiErrorsCounter.Get())
	}
}
