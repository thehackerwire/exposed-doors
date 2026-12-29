//go:build windows

package scanner

import (
	"os/exec"
	"strings"

	"github.com/shirou/gopsutil/v3/host"
	"golang.org/x/sys/windows"
)

func platformName(info *host.InfoStat) string {
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command",
		"[Console]::OutputEncoding=[Text.Encoding]::UTF8; (Get-CimInstance Win32_OperatingSystem).Caption")
	if out, err := cmd.Output(); err == nil {
		if s := strings.TrimSpace(string(out)); s != "" {
			return s
		}
	}
	return "Windows " + info.PlatformVersion
}

func isElevated() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}

func rootDiskPath() string {
	return "C:\\"
}

func systemTCPListenCount() int {
	out, err := exec.Command("netstat", "-an", "-p", "tcp").Output()
	if err != nil {
		return -1
	}
	n := 0
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasSuffix(strings.TrimSpace(line), "LISTENING") {
			n++
		}
	}
	return n
}
