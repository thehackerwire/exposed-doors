//go:build darwin

package scanner

import (
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/shirou/gopsutil/v3/host"
)

func platformName(info *host.InfoStat) string {
	ver := ""
	if out, err := exec.Command("sw_vers", "-productVersion").Output(); err == nil {
		ver = strings.TrimSpace(string(out))
	}
	if ver == "" {
		ver = info.PlatformVersion
	}
	arch := runtime.GOARCH
	if arch == "" {
		arch = info.KernelArch
	}
	return "macOS " + ver + " (" + arch + ")"
}

func isElevated() bool {
	return os.Geteuid() == 0
}

func rootDiskPath() string {
	return "/System/Volumes/Data"
}

func systemTCPListenCount() int {
	out, err := exec.Command("netstat", "-an", "-p", "tcp").Output()
	if err != nil {
		return -1
	}
	n := 0
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasSuffix(strings.TrimSpace(line), "LISTEN") {
			n++
		}
	}
	return n
}
