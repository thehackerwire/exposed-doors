package scanner

import (
	"context"
	"fmt"
	"os"
	"os/user"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/process"
)

type Scanner struct {
	Options  Options
	Elevated bool
	Version  string
	Progress func(Progress)

	ctx       context.Context
	procCache map[int32]procInfo
}

func New(opts Options, version string, progress func(Progress)) *Scanner {
	if opts.UPnPTimeoutMs <= 0 || opts.UPnPTimeoutMs > 10000 {
		opts.UPnPTimeoutMs = 2500
	}
	if progress == nil {
		progress = func(Progress) {}
	}
	return &Scanner{Options: opts, Version: version, Progress: progress, procCache: map[int32]procInfo{}}
}

func (s *Scanner) emit(stage string, pct int, msg string) {
	s.Progress(Progress{Stage: stage, Percent: pct, Message: msg})
}

func (s *Scanner) Run(ctx context.Context) *Report {
	if ctx == nil {
		ctx = context.Background()
	}
	s.ctx = ctx
	start := time.Now()
	r := &Report{
		Version:    s.Version,
		Timestamp:  start,
		Elevated:   s.Elevated,
		Options:    s.Options,
		Listeners:  []Listener{},
		Interfaces: []InterfaceInfo{},
		Shares:     []Share{},
		UPnP:       []UPnPDevice{},
		Findings:   []Finding{},
		Errors:     []string{},
	}

	var upnpMu sync.Mutex
	upnpDone := make(chan struct{})
	if s.Options.CheckUPnP {
		go func() {
			defer close(upnpDone)
			devs, err := discoverUPnP(ctx, s.Options.UPnPTimeoutMs)
			upnpMu.Lock()
			r.UPnP = devs
			upnpMu.Unlock()
			if err != nil {
				s.addError(r, "upnp: "+err.Error())
			}
		}()
	} else {
		close(upnpDone)
	}

	s.emit("interfaces", 5, "Enumerating network interfaces")
	if err := s.collectInterfaces(r); err != nil {
		s.addError(r, "interfaces: "+err.Error())
	}
	s.emit("host", 15, "Collecting host information")
	if errs := s.collectHost(r); len(errs) > 0 {
		r.Errors = append(r.Errors, errs...)
	}
	if ctx.Err() != nil {
		return r
	}

	s.emit("ports", 30, "Enumerating listening sockets")
	s.collectListeners(r)

	if s.Options.CheckFirewall {
		s.emit("firewall", 50, "Checking firewall posture")
		r.Firewall = checkFirewall()
	}
	if s.Options.CheckShares {
		s.emit("shares", 62, "Checking file shares")
		shares, err := checkShares()
		r.Shares = shares
		if err != nil {
			s.addError(r, "shares: "+err.Error())
		}
	}
	if s.Options.CheckResources {
		s.emit("resources", 74, "Sampling CPU, memory and disk")
		r.Resources = collectResources()
	}

	s.emit("upnp", 84, "Waiting for UPnP responses")
	select {
	case <-upnpDone:
	case <-ctx.Done():
	case <-time.After(time.Duration(s.Options.UPnPTimeoutMs+1500) * time.Millisecond):
	}
	upnpMu.Lock()
	sort.Slice(r.UPnP, func(i, j int) bool { return r.UPnP[i].USN < r.UPnP[j].USN })
	upnpMu.Unlock()

	s.emit("analysis", 94, "Scoring exposure")
	analyse(r)
	sort.SliceStable(r.Findings, func(i, j int) bool { return severityRank(r.Findings[i].Severity) < severityRank(r.Findings[j].Severity) })

	r.DurationMS = time.Since(start).Milliseconds()
	s.emit("done", 100, fmt.Sprintf("Scan completed in %s", fmtDuration(r.DurationMS)))
	return r
}

func (s *Scanner) addError(r *Report, msg string) {
	r.Errors = append(r.Errors, msg)
	s.Progress(Progress{Stage: "error", Message: msg})
}

func (s *Scanner) collectHost(r *Report) []string {
	var errs []string
	info, err := host.Info()
	h := HostInfo{Platform: runtime.GOOS}
	if err != nil {
		errs = append(errs, "host info: "+err.Error())
		h.Hostname, _ = os.Hostname()
	} else {
		h.Hostname = info.Hostname
		h.Kernel = info.KernelVersion
		h.Arch = info.KernelArch
		h.OS = platformName(info)
		h.IPv4 = []string{}
		h.IPv6 = []string{}
	}
	if h.OS == "" {
		h.OS = runtime.GOOS
	}
	if h.Arch == "" {
		h.Arch = runtime.GOARCH
	}
	if h.Hostname == "" {
		h.Hostname = "localhost"
	}
	uptime, err := host.Uptime()
	if err == nil {
		h.Uptime = fmtUptime(uptime)
	}
	if u, err := user.Current(); err == nil && u.Username != "" {
		h.User = u.Username
	} else {
		h.User = os.Getenv("USER")
	}
	h.IsAdmin = isElevated()
	for _, ii := range r.Interfaces {
		for _, ip := range ii.IPs {
			if strings.Contains(ip, ":") {
				h.IPv6 = append(h.IPv6, ip)
			} else {
				h.IPv4 = append(h.IPv4, ip)
			}
		}
	}
	r.Host = h
	return errs
}

type procInfo struct {
	Name    string
	Exe     string
	Cmdline string
	User    string
}

func (s *Scanner) lookupProcess(pid int32) procInfo {
	if p, ok := s.procCache[pid]; ok {
		return p
	}
	info := procInfo{Name: fmt.Sprintf("pid %d", pid)}
	if p, err := process.NewProcess(pid); err == nil {
		if v, err := p.Name(); err == nil && v != "" {
			info.Name = v
		}
		if v, err := p.Exe(); err == nil && v != "" {
			info.Exe = v
		}
		if v, err := p.Cmdline(); err == nil {
			if len(v) > 120 {
				v = v[:117] + "..."
			}
			info.Cmdline = v
		}
		if v, err := p.Username(); err == nil && v != "" {
			info.User = v
		}
	}
	s.procCache[pid] = info
	return info
}

func fmtUptime(sec uint64) string {
	d := sec / 86400
	h := (sec % 86400) / 3600
	m := (sec % 3600) / 60
	switch {
	case d > 0:
		return fmt.Sprintf("%dd %dh", d, h)
	case h > 0:
		return fmt.Sprintf("%dh %dm", h, m)
	default:
		return fmt.Sprintf("%dm", m)
	}
}

func fmtDuration(ms int64) string {
	if ms < 1000 {
		return fmt.Sprintf("%dms", ms)
	}
	return fmt.Sprintf("%.1fs", float64(ms)/1000)
}

func severityRank(sev string) int {
	switch sev {
	case "critical":
		return 0
	case "high":
		return 1
	case "medium":
		return 2
	case "low":
		return 3
	default:
		return 4
	}
}
