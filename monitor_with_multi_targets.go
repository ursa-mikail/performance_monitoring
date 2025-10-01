package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/prometheus-community/pro-bing"
)

type LatencyResult struct {
	Target     string
	Min        time.Duration
	Max        time.Duration
	Avg        time.Duration
	StdDev     time.Duration
	PacketLoss float64
	Error      error
}

type LatencyTest struct {
	Targets []string
	Count   int
	Timeout time.Duration
}

func NewLatencyTest(targets []string, count int, timeout time.Duration) *LatencyTest {
	return &LatencyTest{
		Targets: targets,
		Count:   count,
		Timeout: timeout,
	}
}

func (lt *LatencyTest) Run() map[string]LatencyResult {
	results := make(map[string]LatencyResult)
	var wg sync.WaitGroup
	var mutex sync.Mutex

	for _, target := range lt.Targets {
		wg.Add(1)
		go func(t string) {
			defer wg.Done()
			result := lt.testLatency(t)
			mutex.Lock()
			results[t] = result
			mutex.Unlock()
		}(target)
	}

	wg.Wait()
	return results
}

func (lt *LatencyTest) testLatency(target string) LatencyResult {
	pinger, err := probing.NewPinger(target)
	if err != nil {
		return LatencyResult{Target: target, Error: err}
	}

	pinger.Count = lt.Count
	pinger.Timeout = lt.Timeout
	
	if err := pinger.Run(); err != nil {
		return LatencyResult{Target: target, Error: err}
	}

	stats := pinger.Statistics()
	return LatencyResult{
		Target:     target,
		Min:        stats.MinRtt,
		Max:        stats.MaxRtt,
		Avg:        stats.AvgRtt,
		StdDev:     stats.StdDevRtt,
		PacketLoss: stats.PacketLoss,
	}
}

func (lt *LatencyTest) PrintResults(results map[string]LatencyResult) {
	fmt.Printf("\n=== Latency Test Results ===\n")
	fmt.Printf("Targets: %v, Count: %d, Timeout: %v\n\n", lt.Targets, lt.Count, lt.Timeout)

	for target, result := range results {
		if result.Error != nil {
			fmt.Printf("❌ %s: Error - %v\n", target, result.Error)
			continue
		}
		fmt.Printf("🌐 %s:\n", target)
		fmt.Printf("   Avg: %v, Min: %v, Max: %v\n", result.Avg, result.Min, result.Max)
		fmt.Printf("   StdDev: %v, Packet Loss: %.2f%%\n", result.StdDev, result.PacketLoss)
		fmt.Println()
	}
}