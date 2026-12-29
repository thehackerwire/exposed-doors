//go:build linux

package scanner

import (
	"os"
	"strings"

	"github.com/shirou/gopsutil/v3/host"
)

func platformName(info *host.InfoStat) string {
	if b, err := os.ReadFile("/etc/os-release"); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				return strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), "\"")
			}
		}
	}
	if info.Platform != "" {
		p := info.Platform
		return strings.ToUpper(p[:1]) + p[1:] + " " + info.PlatformVersion
	}
	return "Linux"
}

func isElevated() bool {
	return os.Geteuid() == 0
}

func rootDiskPath() string {
	return "/"
}

func systemTCPListenCount() int {
	n := 0
	for _, f := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		lines := strings.Split(string(b), "\n")
		for _, line := range lines[1:] {
			fields := strings.Fields(line)
			if len(fields) > 3 && fields[3] == "0A" {
				n++
			}
		}
	}
	return n
}
