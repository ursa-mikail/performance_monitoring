package main

import (
	"fmt"
	"log"
	"time"
)

type MonitorConfig struct {
	Interval         time.Duration
	CPUThreshold     float64
	MemoryThreshold  float64
	DiskThreshold    float64
	LatencyThreshold time.Duration
}

type AlertManager struct {
	config      MonitorConfig
	alerts      map[string]time.Time
	alertCooldown time.Duration
}

func NewAlertManager(config MonitorConfig) *AlertManager {
	return &AlertManager{
		config:      config,
		alerts:      make(map[string]time.Time),
		alertCooldown: 5 * time.Minute,
	}
}

func (am *AlertManager) CheckAlerts(metrics *SystemMetrics, latencyResults map[string]LatencyResult) {
	now := time.Now()
	
	// CPU Alert
	if metrics.CPU.Usage > am.config.CPUThreshold {
		am.triggerAlert("CPU", fmt.Sprintf("CPU usage %.2f%% exceeds threshold %.2f%%", 
			metrics.CPU.Usage, am.config.CPUThreshold), now)
	}

	// Memory Alert
	if metrics.Memory.UsedPercent > am.config.MemoryThreshold {
		am.triggerAlert("Memory", fmt.Sprintf("Memory usage %.2f%% exceeds threshold %.2f%%", 
			metrics.Memory.UsedPercent, am.config.MemoryThreshold), now)
	}

	// Disk Alert
	if metrics.Disk.UsedPercent > am.config.DiskThreshold {
		am.triggerAlert("Disk", fmt.Sprintf("Disk usage %.2f%% exceeds threshold %.2f%%", 
			metrics.Disk.UsedPercent, am.config.DiskThreshold), now)
	}

	// Latency Alerts
	for target, result := range latencyResults {
		if result.Avg > am.config.LatencyThreshold {
			am.triggerAlert(fmt.Sprintf("Latency-%s", target), 
				fmt.Sprintf("Latency to %s: %v exceeds threshold %v", 
					target, result.Avg, am.config.LatencyThreshold), now)
		}
	}
}

func (am *AlertManager) triggerAlert(alertType, message string, now time.Time) {
	if lastAlert, exists := am.alerts[alertType]; exists {
		if now.Sub(lastAlert) < am.alertCooldown {
			return // Still in cooldown period
		}
	}
	
	am.alerts[alertType] = now
	log.Printf("🚨 ALERT: %s - %s", alertType, message)
}