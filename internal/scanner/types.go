package scanner

import (
	"strings"
	"time"
)

type Options struct {
	IncludeLoopback bool `json:"includeLoopback"`
	IncludeIPv6     bool `json:"includeIpv6"`
	IncludeKernel   bool `json:"includeKernel"`
	CheckFirewall   bool `json:"checkFirewall"`
	CheckShares     bool `json:"checkShares"`
	CheckUPnP       bool `json:"checkUpnp"`
	CheckResources  bool `json:"checkResources"`
	UPnPTimeoutMs   int  `json:"upnpTimeoutMs"`
}

func DefaultOptions() Options {
	return Options{
		IncludeLoopback: true,
		IncludeIPv6:     true,
		IncludeKernel:   false,
		CheckFirewall:   true,
		CheckShares:     true,
		CheckUPnP:       true,
		CheckResources:  true,
		UPnPTimeoutMs:   2500,
	}
}

func (o Options) Summary() string {
	parts := []string{}
	if o.IncludeLoopback {
		parts = append(parts, "loopback included")
	} else {
		parts = append(parts, "loopback hidden")
	}
	if !o.CheckFirewall {
		parts = append(parts, "no firewall check")
	}
	if !o.CheckShares {
		parts = append(parts, "no share check")
	}
	if !o.CheckUPnP {
		parts = append(parts, "no upnp")
	}
	return strings.Join(parts, ", ")
}

type HostInfo struct {
	Hostname   string   `json:"hostname"`
	Platform   string   `json:"platform"`
	OS         string   `json:"os"`
	Kernel     string   `json:"kernel"`
	Arch       string   `json:"arch"`
	Uptime     string   `json:"uptime"`
	User       string   `json:"user"`
	IsAdmin    bool     `json:"isAdmin"`
	IPv4       []string `json:"ipv4"`
	IPv6       []string `json:"ipv6"`
}

type Listener struct {
	Proto    string `json:"proto"`
	Addr     string `json:"addr"`
	Port     uint32 `json:"port"`
	PID      int32  `json:"pid"`
	Process  string `json:"process"`
	Path     string `json:"path"`
	Cmdline  string `json:"cmdline"`
	User     string `json:"user"`
	Exposure string `json:"exposure"`
	Service  string `json:"service"`
	Note     string `json:"note"`
}

type InterfaceInfo struct {
	Name     string   `json:"name"`
	MAC      string   `json:"mac"`
	IPs      []string `json:"ips"`
	Up       bool     `json:"up"`
	Loopback bool     `json:"loopback"`
}

type FirewallProfile struct {
	Name    string `json:"name"`
	State   string `json:"state"`
	Policy  string `json:"policy"`
	Enabled bool   `json:"enabled"`
}

type FirewallStatus struct {
	Name            string            `json:"name"`
	State           string            `json:"state"`
	BlockAll        bool              `json:"blockAll"`
	Stealth         bool              `json:"stealth"`
	HasStealth      bool              `json:"hasStealth"`
	AllowedApps     int               `json:"allowedApps"`
	BlockedApps     int               `json:"blockedApps"`
	Profiles        []FirewallProfile `json:"profiles"`
	Details         []string          `json:"details"`
	Raw             string            `json:"raw"`
	Error           string            `json:"error"`
}

type Share struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Protocol string `json:"protocol"`
	Enabled  bool   `json:"enabled"`
	Guest    bool   `json:"guest"`
	ReadOnly bool   `json:"readOnly"`
	Default  bool   `json:"default"`
	Note     string `json:"note"`
}

type UPnPDevice struct {
	USN          string `json:"usn"`
	ST           string `json:"st"`
	Location     string `json:"location"`
	Server       string `json:"server"`
	FriendlyName string `json:"friendlyName"`
	From         string `json:"from"`
}

type ResourceUsage struct {
	CPUPercent  float64 `json:"cpuPercent"`
	MemUsed     uint64  `json:"memUsed"`
	MemTotal    uint64  `json:"memTotal"`
	MemPercent  float64 `json:"memPercent"`
	DiskPath    string  `json:"diskPath"`
	DiskUsed    uint64  `json:"diskUsed"`
	DiskTotal   uint64  `json:"diskTotal"`
	DiskPercent float64 `json:"diskPercent"`
}

type Finding struct {
	Severity string `json:"severity"`
	Title    string `json:"title"`
	Detail   string `json:"detail"`
}

type Report struct {
	Version          string          `json:"version"`
	Timestamp        time.Time       `json:"timestamp"`
	DurationMS       int64           `json:"durationMs"`
	Elevated         bool            `json:"elevated"`
	Options          Options         `json:"options"`
	Host             HostInfo        `json:"host"`
	Exposure         int             `json:"exposure"`
	Grade            string          `json:"grade"`
	ExposedCount     int             `json:"exposedCount"`
	LoopbackCount    int             `json:"loopbackCount"`
	HiddenLoopback   int             `json:"hiddenLoopback"`
	TCPSystemCount   int             `json:"tcpSystemCount"`
	TCPAttributed    int             `json:"tcpAttributed"`
	Listeners        []Listener      `json:"listeners"`
	Interfaces       []InterfaceInfo `json:"interfaces"`
	Firewall         *FirewallStatus `json:"firewall"`
	Shares           []Share         `json:"shares"`
	UPnP             []UPnPDevice    `json:"upnp"`
	Resources        *ResourceUsage  `json:"resources"`
	Findings         []Finding       `json:"findings"`
	Errors           []string        `json:"errors"`
}

type Progress struct {
	Stage    string `json:"stage"`
	Percent  int    `json:"percent"`
	Message  string `json:"message"`
}

func (r *Report) CountSeverity(sev string) int {
	n := 0
	for _, f := range r.Findings {
		if f.Severity == sev {
			n++
		}
	}
	return n
}
