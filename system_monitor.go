package main

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

type SystemMetrics struct {
	Timestamp   time.Time
	CPU         CPUMetrics
	Memory      MemoryMetrics
	Disk        DiskMetrics
	Network     NetworkMetrics
	Load        LoadMetrics
}

type CPUMetrics struct {
	Usage    float64
	User     float64
	System   float64
	Idle     float64
	Cores    int
}

type MemoryMetrics struct {
	Total       uint64
	Used        uint64
	UsedPercent float64
	Available   uint64
}

type DiskMetrics struct {
	Total       uint64
	Used        uint64
	UsedPercent float64
	ReadBytes   uint64
	WriteBytes  uint64
}

type NetworkMetrics struct {
	BytesSent   uint64
	BytesRecv   uint64
	PacketsSent uint64
	PacketsRecv uint64
}

type LoadMetrics struct {
	Load1  float64
	Load5  float64
	Load15 float64
}

func CollectSystemMetrics() (*SystemMetrics, error) {
	metrics := &SystemMetrics{Timestamp: time.Now()}

	// CPU Metrics
	if cpuPercents, err := cpu.Percent(time.Second, false); err == nil && len(cpuPercents) > 0 {
		metrics.CPU.Usage = cpuPercents[0]
	}
	
	if cpuTimes, err := cpu.Times(false); err == nil && len(cpuTimes) > 0 {
		total := cpuTimes[0].User + cpuTimes[0].System + cpuTimes[0].Idle
		if total > 0 {
			metrics.CPU.User = (cpuTimes[0].User / total) * 100
			metrics.CPU.System = (cpuTimes[0].System / total) * 100
			metrics.CPU.Idle = (cpuTimes[0].Idle / total) * 100
		}
	}
	
	if cpuCount, err := cpu.Counts(true); err == nil {
		metrics.CPU.Cores = cpuCount
	}

	// Memory Metrics
	if memInfo, err := mem.VirtualMemory(); err == nil {
		metrics.Memory = MemoryMetrics{
			Total:       memInfo.Total,
			Used:        memInfo.Used,
			UsedPercent: memInfo.UsedPercent,
			Available:   memInfo.Available,
		}
	}

	// Disk Metrics
	if diskUsage, err := disk.Usage("/"); err == nil {
		metrics.Disk.Total = diskUsage.Total
		metrics.Disk.Used = diskUsage.Used
		metrics.Disk.UsedPercent = diskUsage.UsedPercent
	}

	// Network Metrics
	if netIO, err := net.IOCounters(false); err == nil && len(netIO) > 0 {
		metrics.Network = NetworkMetrics{
			BytesSent:   netIO[0].BytesSent,
			BytesRecv:   netIO[0].BytesRecv,
			PacketsSent: netIO[0].PacketsSent,
			PacketsRecv: netIO[0].PacketsRecv,
		}
	}

	// Load Metrics
	if loadAvg, err := load.Avg(); err == nil {
		metrics.Load = LoadMetrics{
			Load1:  loadAvg.Load1,
			Load5:  loadAvg.Load5,
			Load15: loadAvg.Load15,
		}
	}

	return metrics, nil
}

func (m *SystemMetrics) Print() {
	fmt.Printf("\n=== System Metrics - %s ===\n", m.Timestamp.Format("2006-01-02 15:04:05"))
	fmt.Printf("CPU: %.2f%% (User: %.2f%%, System: %.2f%%, Idle: %.2f%%) Cores: %d\n",
		m.CPU.Usage, m.CPU.User, m.CPU.System, m.CPU.Idle, m.CPU.Cores)
	fmt.Printf("Memory: %.2f%% used (%.2f GB / %.2f GB)\n",
		m.Memory.UsedPercent,
		float64(m.Memory.Used)/1024/1024/1024,
		float64(m.Memory.Total)/1024/1024/1024)
	fmt.Printf("Disk: %.2f%% used (%.2f GB / %.2f GB)\n",
		m.Disk.UsedPercent,
		float64(m.Disk.Used)/1024/1024/1024,
		float64(m.Disk.Total)/1024/1024/1024)
	fmt.Printf("Load Average: %.2f, %.2f, %.2f\n",
		m.Load.Load1, m.Load.Load5, m.Load.Load15)
	fmt.Printf("Network: ↑ %.2f MB, ↓ %.2f MB\n",
		float64(m.Network.BytesSent)/1024/1024,
		float64(m.Network.BytesRecv)/1024/1024)
}

