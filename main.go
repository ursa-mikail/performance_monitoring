package main

import (
    "encoding/json"
    "fmt"
    "log"
    "os"
    "os/signal"
    "strings"
    "syscall"
    "time"
)

func main() {
    // Configuration
    config := MonitorConfig{
        Interval:         10 * time.Second,
        CPUThreshold:     80.0,
        MemoryThreshold:  85.0,
        DiskThreshold:    90.0,
        LatencyThreshold: 100 * time.Millisecond,
    }

    alertManager := NewAlertManager(config)
    latencyTest := NewLatencyTest([]string{"google.com", "github.com", "stackoverflow.com"}, 5, 10*time.Second)

    // Setup graceful shutdown
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

    // Run benchmark for the entire session
    sessionBenchmark := NewBenchmark()

    // Continuous monitoring loop
    ticker := time.NewTicker(config.Interval)
    defer ticker.Stop()

    maxIterations := 2

    fmt.Println("🚀 Starting System Monitor...")
    fmt.Printf("Monitoring interval: %v\n", config.Interval)
    fmt.Printf("Thresholds - CPU: %.1f%%, Memory: %.1f%%, Disk: %.1f%%, Latency: %v\n",
        config.CPUThreshold, config.MemoryThreshold, config.DiskThreshold, config.LatencyThreshold)
    fmt.Printf("Running for %d iterations (Press Ctrl+C to stop early)\n\n", maxIterations)

    iterationCount := 0

    for iterationCount < maxIterations {
        select {
        case <-ticker.C:
            iterationCount++
            fmt.Printf("\n--- Iteration %d ---\n", iterationCount)

            // Benchmark metrics collection
            metricsBenchmark := NewBenchmark()
            metrics, err := CollectSystemMetrics()
            if err != nil {
                log.Printf("Error collecting metrics: %v", err)
                continue
            }
            metricsResult := metricsBenchmark.Measure("Metrics Collection")

            // Benchmark latency tests
            latencyBenchmark := NewBenchmark()
            latencyResults := latencyTest.Run()
            latencyResult := latencyBenchmark.Measure("Latency Tests")

            // Print results
            metrics.Print()
            latencyTest.PrintResults(latencyResults)

            // Check alerts
            alertBenchmark := NewBenchmark()
            alertManager.CheckAlerts(metrics, latencyResults)
            alertResult := alertBenchmark.Measure("Alert Checking")

            // Print benchmarks for this iteration
            fmt.Println("=== Performance Metrics ===")
            metricsResult.Print()
            latencyResult.Print()
            alertResult.Print()

            // Export to JSON
            exportBenchmark := NewBenchmark()
            if err := exportToJSON(metrics, latencyResults, iterationCount); err != nil {
                log.Printf("Error exporting to JSON: %v", err)
            } else {
                fmt.Printf("✅ Metrics exported to metrics-%d.json\n", time.Now().Unix())
            }
            exportResult := exportBenchmark.Measure("JSON Export")
            exportResult.Print()

        case <-sigChan:
            fmt.Println("\n\n🛑 Shutting down gracefully...")

            // Final benchmark results for entire session
            fmt.Println("\n" + strings.Repeat("=", 50))
            fmt.Println("SESSION SUMMARY")
            fmt.Println(strings.Repeat("=", 50))
            sessionResult := sessionBenchmark.Measure("Total Monitoring Session")
            sessionResult.Print()

            fmt.Printf("Total iterations completed: %d\n", iterationCount)
            if iterationCount > 0 {
                fmt.Printf("Average time per iteration: %v\n", sessionResult.Duration/time.Duration(iterationCount))
            }
            fmt.Println("\n👋 Goodbye!")
            return
        }
    }

    // Normal completion after N iterations
    fmt.Printf("\n\n✅ Completed all %d iterations!\n", maxIterations)
    fmt.Println("\n" + strings.Repeat("=", 50))
    fmt.Println("SESSION SUMMARY")
    fmt.Println(strings.Repeat("=", 50))
    sessionResult := sessionBenchmark.Measure("Total Monitoring Session")
    sessionResult.Print()

    fmt.Printf("Total iterations completed: %d\n", iterationCount)
    fmt.Printf("Average time per iteration: %v\n", sessionResult.Duration/time.Duration(iterationCount))
    fmt.Println("\n👋 Goodbye!")
}

func exportToJSON(metrics *SystemMetrics, latencyResults map[string]LatencyResult, iteration int) error {
    type ExportData struct {
        Iteration      int                          `json:"iteration"`
        SystemMetrics  *SystemMetrics               `json:"system_metrics"`
        LatencyResults map[string]LatencyResult     `json:"latency_results"`
        Timestamp      time.Time                    `json:"timestamp"`
    }

    data := ExportData{
        Iteration:      iteration,
        SystemMetrics:  metrics,
        LatencyResults: latencyResults,
        Timestamp:      time.Now(),
    }

    filename := fmt.Sprintf("metrics-%d.json", time.Now().Unix())
    file, err := os.Create(filename)
    if err != nil {
        return err
    }
    defer file.Close()

    encoder := json.NewEncoder(file)
    encoder.SetIndent("", "  ")
    return encoder.Encode(data)
}


/*
SETUP INSTRUCTIONS:
==================

1. Initialize the module:
   go mod init performance_monitoring

2. Install dependencies:
   go get github.com/prometheus-community/pro-bing@latest
   go get github.com/shirou/gopsutil/v3@latest

3. Tidy up:
   go mod tidy

4. Run the application:
   go run .

FEATURES:
=========
✅ Comprehensive Metrics: CPU, memory, disk, network, load average
✅ Multi-target Latency Testing: Test multiple hosts concurrently
✅ Alerting System: Configurable thresholds with cooldown periods
✅ Benchmarking: Measure performance of ALL operations
✅ JSON Export: Save metrics for analysis with iteration tracking
✅ Concurrent Operations: Efficient parallel testing
✅ Configurable: Easy to adjust intervals and thresholds
✅ Graceful Shutdown: Clean exit with session summary
✅ Performance Tracking: Benchmarks for each component per iteration

WHAT'S NEW:
===========
- Benchmarking for metrics collection, latency tests, alerts, and exports
- Graceful shutdown handler (Ctrl+C)
- Session summary with total statistics
- Iteration tracking in exports
- Better formatted output with performance metrics
- Average iteration time calculation

go mod tidy
go clean -modcache
go mod download

go mod init performance_monitoring
go mod tidy
go mod vendor
go run .

alternatively:
use Makefile
```
make clean
make all
```

Comprehensive Metrics: CPU, memory, disk, network, load average
Multi-target Latency Testing: Test multiple hosts concurrently
Alerting System: Configurable thresholds with cooldown periods
Benchmarking: Measure performance of operations
JSON Export: Save metrics for analysis
Concurrent Operations: Efficient parallel testing
Configurable: Easy to adjust intervals and thresholds
*/
