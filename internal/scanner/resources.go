package scanner

import (
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
)

func collectResources() *ResourceUsage {
	ru := &ResourceUsage{DiskPath: rootDiskPath()}
	if pct, err := cpu.Percent(700*time.Millisecond, false); err == nil && len(pct) > 0 {
		ru.CPUPercent = round1(pct[0])
	}
	if vm, err := mem.VirtualMemory(); err == nil {
		ru.MemUsed = vm.Used
		ru.MemTotal = vm.Total
		ru.MemPercent = round1(vm.UsedPercent)
	}
	if du, err := disk.Usage(ru.DiskPath); err == nil {
		ru.DiskUsed = du.Used
		ru.DiskTotal = du.Total
		ru.DiskPercent = round1(du.UsedPercent)
	}
	return ru
}

func round1(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}
