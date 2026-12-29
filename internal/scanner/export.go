package scanner

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html/template"
	"path/filepath"
	"strings"
	"time"
)

const (
	SiteURL    = "https://thehackerwire.com"
	RepoURL    = "https://github.com/thehackerwire/exposed-doors"
	BarWidth   = 22
	ExportJSON = "json"
	ExportCSV  = "csv"
	ExportHTML = "html"
	ExportTXT  = "txt"
)

var ExportKinds = []string{ExportJSON, ExportCSV, ExportHTML, ExportTXT}

func (r *Report) ToJSON() ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (r *Report) ToCSV() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"proto", "address", "port", "pid", "process", "user", "path", "exposure", "service", "cmdline"})
	for _, l := range r.Listeners {
		_ = w.Write([]string{l.Proto, l.Addr, fmt.Sprint(l.Port), fmt.Sprint(l.PID), l.Process, l.User, l.Path, l.Exposure, l.Service, l.Cmdline})
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func (r *Report) ToHTML() ([]byte, error) {
	funcs := template.FuncMap{
		"endpoint": endpoint,
		"bytes":    fmtBytes,
		"bar":      Bar,
		"lower":    strings.ToLower,
		"ts":       func(t time.Time) string { return t.Format("2006-01-02 15:04:05") },
	}
	tmpl, err := template.New("report").Funcs(funcs).Parse(htmlTemplate)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, r); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (r *Report) ToText() string {
	var b strings.Builder
	line := strings.Repeat("=", 80)
	dash := strings.Repeat("-", 80)
	sep := func(title string) {
		b.WriteString("\n" + title + "\n" + dash + "\n")
	}
	fmt.Fprintf(&b, "%s\n EXPOSED DOORS v%s - Exposure Report\n%s\n", line, r.Version, line)
	fmt.Fprintf(&b, " Generated   : %s\n", r.Timestamp.Format("2006-01-02 15:04:05"))
	fmt.Fprintf(&b, " Duration    : %s\n", fmtDuration(r.DurationMS))
	priv := "user (limited)"
	if r.Elevated || r.Host.IsAdmin {
		priv = "administrator"
	}
	fmt.Fprintf(&b, " Privileges  : %s\n", priv)
	fmt.Fprintf(&b, " Host        : %s\n", r.Host.Hostname)
	fmt.Fprintf(&b, " OS          : %s\n", r.Host.OS)
	if r.Host.Uptime != "" {
		fmt.Fprintf(&b, " Uptime      : %s\n", r.Host.Uptime)
	}
	fmt.Fprintf(&b, " User        : %s\n", r.Host.User)
	if len(r.Host.IPv4) > 0 {
		fmt.Fprintf(&b, " IPv4        : %s\n", strings.Join(r.Host.IPv4, ", "))
	}

	sep(fmt.Sprintf("EXPOSURE SCORE: %d/100 (%s)", r.Exposure, r.Grade))
	fmt.Fprintf(&b, " %s  %d/100\n", Bar(r.Exposure), r.Exposure)
	fmt.Fprintf(&b, " Exposed listeners  - %d\n", r.ExposedCount)
	fmt.Fprintf(&b, " Loopback-only      - %d\n", r.LoopbackCount)
	fw := "not checked"
	if r.Firewall != nil {
		fw = strings.ToUpper(r.Firewall.State)
	}
	fmt.Fprintf(&b, " Firewall           - %s\n", fw)
	fmt.Fprintf(&b, " Shares enabled     - %d\n", r.EnabledShares())
	fmt.Fprintf(&b, " UPnP devices       - %d\n", len(r.UPnP))
	fmt.Fprintf(&b, " Findings           - %d critical, %d high, %d medium, %d low, %d info\n",
		r.CountSeverity("critical"), r.CountSeverity("high"), r.CountSeverity("medium"), r.CountSeverity("low"), r.CountSeverity("info"))

	if r.Resources != nil {
		sep("SYSTEM RESOURCES")
		fmt.Fprintf(&b, " %-17s %s  %5.1f%%\n", "CPU", Bar(int(r.Resources.CPUPercent)), r.Resources.CPUPercent)
		fmt.Fprintf(&b, " %-17s %s  %5.1f%%  (%s / %s)\n", "Memory", Bar(int(r.Resources.MemPercent)), r.Resources.MemPercent, fmtBytes(r.Resources.MemUsed), fmtBytes(r.Resources.MemTotal))
		fmt.Fprintf(&b, " %-17s %s  %5.1f%%  (%s / %s)\n", padRight("Disk ("+filepath.Base(r.Resources.DiskPath)+")", 17), Bar(int(r.Resources.DiskPercent)), r.Resources.DiskPercent, fmtBytes(r.Resources.DiskUsed), fmtBytes(r.Resources.DiskTotal))
	}

	sep("FINDINGS")
	if len(r.Findings) == 0 {
		b.WriteString(" No findings. Nice.\n")
	}
	for _, f := range r.Findings {
		fmt.Fprintf(&b, " [%-8s] %s\n", strings.ToUpper(f.Severity), f.Title)
		if f.Detail != "" {
			fmt.Fprintf(&b, "            %s\n", f.Detail)
		}
	}

	sep(fmt.Sprintf("LISTENING PORTS (%d)", len(r.Listeners)))
	fmt.Fprintf(&b, " %-5s %-25s %5s %7s %-22s %-14s %-10s %s\n", "PROTO", "ADDRESS", "PORT", "PID", "PROCESS", "USER", "EXPOSURE", "SERVICE")
	for _, l := range r.Listeners {
		fmt.Fprintf(&b, " %-5s %-25s %5d %7d %-22s %-14s %-10s %s\n", l.Proto, l.Addr, l.Port, l.PID, trunc(l.Process, 22), trunc(l.User, 14), l.Exposure, l.Service)
		if l.Path != "" {
			fmt.Fprintf(&b, "       %s\n", l.Path)
		}
	}

	if r.Firewall != nil {
		sep("FIREWALL")
		fmt.Fprintf(&b, " Name          : %s\n", r.Firewall.Name)
		fmt.Fprintf(&b, " State         : %s\n", strings.ToUpper(r.Firewall.State))
		if r.Firewall.HasStealth {
			fmt.Fprintf(&b, " Stealth mode  : %s\n", yesNo(r.Firewall.Stealth))
		}
		fmt.Fprintf(&b, " Block all     : %s\n", yesNo(r.Firewall.BlockAll))
		for _, p := range r.Firewall.Profiles {
			fmt.Fprintf(&b, " Profile       : %-10s %s (%s)\n", p.Name, strings.ToUpper(p.State), p.Policy)
		}
		for _, d := range r.Firewall.Details {
			fmt.Fprintf(&b, " %s\n", d)
		}
		if r.Firewall.Error != "" {
			fmt.Fprintf(&b, " Error         : %s\n", r.Firewall.Error)
		}
	}

	if len(r.Shares) > 0 {
		sep("FILE SHARES")
		for _, s := range r.Shares {
			fmt.Fprintf(&b, " %-10s %-7s %-40s %s\n", s.Protocol, yesNo(s.Enabled), trunc(s.Path, 40), s.Name)
			if s.Guest {
				b.WriteString("            guest access allowed\n")
			}
		}
	}

	if len(r.UPnP) > 0 {
		sep("UPNP / SSDP DEVICES")
		for _, d := range r.UPnP {
			fmt.Fprintf(&b, " %s\n", describeUPnP(d))
			fmt.Fprintf(&b, "            %s\n", d.Location)
		}
	}

	sep("NETWORK INTERFACES")
	for _, i := range r.Interfaces {
		fmt.Fprintf(&b, " %-8s %-18s %s\n", i.Name, i.MAC, strings.Join(i.IPs, ", "))
	}

	if len(r.Errors) > 0 {
		sep("ERRORS")
		for _, e := range r.Errors {
			fmt.Fprintf(&b, " %s\n", e)
		}
	}
	fmt.Fprintf(&b, "\nGenerated by Exposed Doors v%s - %s\n", r.Version, SiteURL)
	return b.String()
}

func (r *Report) Export(kind string) ([]byte, string, error) {
	switch kind {
	case ExportJSON:
		b, err := r.ToJSON()
		return b, "json", err
	case ExportCSV:
		b, err := r.ToCSV()
		return b, "csv", err
	case ExportHTML:
		b, err := r.ToHTML()
		return b, "html", err
	case ExportTXT:
		return []byte(r.ToText()), "txt", nil
	}
	return nil, "", fmt.Errorf("unknown export format %q", kind)
}

func Bar(pct int) string {
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	filled := (pct*BarWidth + 50) / 100
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", BarWidth-filled) + "]"
}

func fmtBytes(u uint64) string {
	const unit = 1024.0
	switch {
	case u >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(u)/(unit*unit*unit))
	case u >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(u)/(unit*unit))
	case u >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(u)/unit)
	default:
		return fmt.Sprintf("%d B", u)
	}
}

func trunc(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}

func padRight(s string, n int) string {
	for len(s) < n {
		s += " "
	}
	return s
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Exposed Doors - {{.Host.Hostname}}</title>
<style>
  :root { --ink:#1c2128; --muted:#5b6672; --line:#d0d6dd; --bg:#f4f6f9; --panel:#fff; --accent:#1f6fd6;
          --critical:#b42318; --high:#d92d20; --medium:#e08a00; --low:#2f7d32; --info:#5b6672; }
  body { margin:0; background:var(--bg); color:var(--ink); font:14px/1.5 ui-monospace, Menlo, Consolas, monospace; }
  .wrap { max-width:1080px; margin:24px auto; padding:0 16px; }
  .banner { font-size:11px; white-space:pre; line-height:1.15; font-weight:700; }
  h1 { font-size:20px; margin:16px 0 4px; }
  h2 { font-size:15px; margin:28px 0 8px; padding-bottom:4px; border-bottom:1px solid var(--line); }
  .meta { color:var(--muted); font-size:12px; }
  .score { display:flex; align-items:center; gap:14px; background:var(--panel); border:1px solid var(--line); padding:12px 14px; margin-top:12px; }
  .bar { letter-spacing:-1px; }
  table { border-collapse:collapse; width:100%; background:var(--panel); border:1px solid var(--line); font-size:12.5px; }
  th, td { padding:6px 8px; border-bottom:1px solid var(--line); text-align:left; vertical-align:top; }
  th { background:#eef1f5; text-transform:uppercase; font-size:11px; letter-spacing:.04em; }
  .sev { display:inline-block; min-width:70px; text-align:center; color:#fff; padding:1px 6px; border-radius:3px; font-size:11px; }
  .critical { background:var(--critical); } .high { background:var(--high); } .medium { background:var(--medium); }
  .low { background:var(--low); } .info { background:var(--info); }
  .wildcard, .network, .link-local { color:var(--high); font-weight:600; } .loopback { color:var(--low); }
  footer { margin-top:32px; color:var(--muted); font-size:12px; border-top:1px solid var(--line); padding-top:10px; }
  a { color:var(--accent); }
</style>
</head>
<body><div class="wrap">
<div class="banner">EXPOSED DOORS</div>
<h1>Exposure Report - {{.Host.Hostname}}</h1>
<div class="meta">Generated {{ts .Timestamp}} by Exposed Doors v{{.Version}} &middot; {{.DurationMS}} ms &middot; {{if or .Elevated .Host.IsAdmin}}administrator{{else}}standard user{{end}}</div>

<div class="score"><span class="bar">{{bar .Exposure}}</span><strong>{{.Exposure}}/100</strong><span>{{.Grade}}</span>
<span class="meta">{{.ExposedCount}} exposed &middot; {{.LoopbackCount}} loopback-only &middot; firewall {{if .Firewall}}{{.Firewall.State}}{{else}}n/a{{end}}</span></div>

<h2>Host</h2>
<table><tr><th>Hostname</th><th>OS</th><th>Kernel</th><th>Uptime</th><th>User</th><th>Addresses</th></tr>
<tr><td>{{.Host.Hostname}}</td><td>{{.Host.OS}}</td><td>{{.Host.Kernel}}</td><td>{{.Host.Uptime}}</td><td>{{.Host.User}}</td><td>{{range .Host.IPv4}}{{.}} {{end}}</td></tr></table>

<h2>Findings</h2>
<table><tr><th>Severity</th><th>Finding</th><th>Detail</th></tr>
{{range .Findings}}<tr><td><span class="sev {{lower .Severity}}">{{lower .Severity}}</span></td><td>{{.Title}}</td><td>{{.Detail}}</td></tr>{{end}}</table>

<h2>Listening Ports ({{len .Listeners}})</h2>
<table><tr><th>Proto</th><th>Endpoint</th><th>PID</th><th>Process</th><th>User</th><th>Exposure</th><th>Service</th></tr>
{{range .Listeners}}<tr><td>{{.Proto}}</td><td>{{endpoint .}}</td><td>{{.PID}}</td><td title="{{.Path}}">{{.Process}}</td><td>{{.User}}</td><td class="{{.Exposure}}">{{.Exposure}}</td><td>{{.Service}}</td></tr>{{end}}</table>

{{if .Firewall}}<h2>Firewall</h2>
<table><tr><th>Name</th><th>State</th><th>Block all</th><th>Profiles</th></tr>
<tr><td>{{.Firewall.Name}}</td><td>{{.Firewall.State}}</td><td>{{if .Firewall.BlockAll}}yes{{else}}no{{end}}</td><td>{{range .Firewall.Profiles}}{{.Name}}={{.State}}; {{end}}</td></tr>
{{range .Firewall.Details}}<tr><td colspan="4">{{.}}</td></tr>{{end}}</table>{{end}}

{{if .Shares}}<h2>File Shares</h2>
<table><tr><th>Protocol</th><th>Path</th><th>Name</th><th>Enabled</th><th>Guest</th></tr>
{{range .Shares}}<tr><td>{{.Protocol}}</td><td>{{.Path}}</td><td>{{.Name}}</td><td>{{if .Enabled}}yes{{else}}no{{end}}</td><td>{{if .Guest}}yes{{else}}no{{end}}</td></tr>{{end}}</table>{{end}}

{{if .UPnP}}<h2>UPnP / SSDP Devices</h2>
<table><tr><th>Device</th><th>From</th><th>Location</th></tr>
{{range .UPnP}}<tr><td>{{if .FriendlyName}}{{.FriendlyName}}{{else}}{{.Usn}}{{end}}</td><td>{{.From}}</td><td>{{.Location}}</td></tr>{{end}}</table>{{end}}

{{if .Resources}}<h2>Resources</h2>
<table><tr><th>CPU</th><th>Memory</th><th>Disk</th></tr>
<tr><td>{{printf "%.1f" .Resources.CPUPercent}}%</td><td>{{printf "%.1f" .Resources.MemPercent}}% ({{bytes .Resources.MemUsed}} / {{bytes .Resources.MemTotal}})</td><td>{{printf "%.1f" .Resources.DiskPercent}}% ({{bytes .Resources.DiskUsed}} / {{bytes .Resources.DiskTotal}})</td></tr></table>{{end}}

<h2>Network Interfaces</h2>
<table><tr><th>Name</th><th>MAC</th><th>Addresses</th></tr>
{{range .Interfaces}}<tr><td>{{.Name}}</td><td>{{.MAC}}</td><td>{{range .IPs}}{{.}} {{end}}</td></tr>{{end}}</table>

<footer>Generated by <a href="{{"https://thehackerwire.com"}}">Exposed Doors</a> v{{.Version}} &middot; open source at <a href="{{"https://github.com/thehackerwire/exposed-doors"}}">github.com/thehackerwire/exposed-doors</a></footer>
</div></body></html>`
