package main

import (
	"fmt"
	"runtime"
	"time"
)

type BenchmarkResult struct {
	Operation     string
	Duration      time.Duration
	MemoryAlloc   uint64
	GoroutineCount int
}

type Benchmark struct {
	startTime time.Time
	startMem  runtime.MemStats
}

func NewBenchmark() *Benchmark {
	b := &Benchmark{}
	b.startTime = time.Now()
	runtime.ReadMemStats(&b.startMem)
	return b
}

func (b *Benchmark) Measure(operation string) *BenchmarkResult {
	var endMem runtime.MemStats
	runtime.ReadMemStats(&endMem)

	return &BenchmarkResult{
		Operation:     operation,
		Duration:      time.Since(b.startTime),
		MemoryAlloc:   endMem.TotalAlloc - b.startMem.TotalAlloc,
		GoroutineCount: runtime.NumGoroutine(),
	}
}

func (br *BenchmarkResult) Print() {
	fmt.Printf("📊 Benchmark: %s\n", br.Operation)
	fmt.Printf("   Duration: %v\n", br.Duration)
	fmt.Printf("   Memory Allocated: %.2f MB\n", float64(br.MemoryAlloc)/1024/1024)
	fmt.Printf("   Goroutines: %d\n", br.GoroutineCount)
	fmt.Println()
}