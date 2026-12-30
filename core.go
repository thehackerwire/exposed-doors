package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/thehackerwire/exposed-doors/internal/scanner"
	"github.com/thehackerwire/exposed-doors/internal/settings"
)

const (
	EventProgress = "scan:progress"
	EventLog      = "app:log"
	maxLogs       = 400
)

type Core struct {
	store    *settings.Store
	mu       sync.Mutex
	settings settings.Settings
	report   *scanner.Report
	scanning bool
	logs     []string
	version  string
	emit     func(event string, data any)
}

func NewCore(version string, emit func(event string, data any)) *Core {
	return &Core{
		version:  version,
		settings: settings.Default(),
		logs:     []string{},
		emit:     emit,
	}
}

func (c *Core) Init() {
	if st, err := settings.New(); err == nil {
		c.mu.Lock()
		c.store = st
		c.settings = st.Load()
		c.report = st.LoadReport()
		rep := c.report
		c.mu.Unlock()
		c.logf("Settings loaded from %s", st.Dir())
		if rep != nil {
			c.logf("Previous scan restored (%s)", rep.Timestamp.Format("2006-01-02 15:04"))
		}
	} else {
		c.mu.Lock()
		c.settings = settings.Default()
		c.mu.Unlock()
		c.logf("Settings storage unavailable: %v", err)
	}
}

func (c *Core) setEmit(emit func(event string, data any)) {
	c.mu.Lock()
	c.emit = emit
	c.mu.Unlock()
}

func (c *Core) logf(format string, args ...any) {
	line := time.Now().Format("15:04:05") + "  " + fmt.Sprintf(format, args...)
	c.mu.Lock()
	c.logs = append(c.logs, line)
	if len(c.logs) > maxLogs {
		c.logs = c.logs[len(c.logs)-maxLogs:]
	}
	emit := c.emit
	c.mu.Unlock()
	if emit != nil {
		emit(EventLog, line)
	}
}

func (c *Core) storeReport(r *scanner.Report) {
	c.mu.Lock()
	c.report = r
	st := c.store
	c.mu.Unlock()
	if st != nil {
		_ = st.SaveReport(r)
	}
}

func (c *Core) GetSettings() settings.Settings {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.settings
}

func (c *Core) SaveSettings(s settings.Settings) error {
	s = s.Sanitised()
	c.mu.Lock()
	c.settings = s
	st := c.store
	c.mu.Unlock()
	c.logf("Settings saved")
	if st != nil {
		return st.Save(s)
	}
	return nil
}

func (c *Core) setLastExportDir(dir string) {
	c.mu.Lock()
	c.settings.LastExportDir = dir
	s := c.settings
	st := c.store
	c.mu.Unlock()
	if st != nil {
		_ = st.Save(s)
	}
}

func (c *Core) GetReport() *scanner.Report {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.report
}

func (c *Core) ClearReport() {
	c.storeReport(nil)
	c.logf("Report cleared")
}

func (c *Core) GetLogs() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.logs))
	copy(out, c.logs)
	return out
}

func (c *Core) Version() string  { return c.version }
func (c *Core) Platform() string { return runtime.GOOS + "/" + runtime.GOARCH }
func (c *Core) ConfigDir() string {
	c.mu.Lock()
	st := c.store
	c.mu.Unlock()
	if st != nil {
		return st.Dir()
	}
	return ""
}

func (c *Core) Scan(ctx context.Context, opts scanner.Options) (*scanner.Report, error) {
	c.mu.Lock()
	if c.scanning {
		c.mu.Unlock()
		return nil, errors.New("a scan is already running")
	}
	c.scanning = true
	emit := c.emit
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		c.scanning = false
		c.mu.Unlock()
	}()

	c.logf("Scan started on %s", opts.Summary())
	sc := scanner.New(opts, c.version, func(p scanner.Progress) {
		if emit != nil {
			emit(EventProgress, p)
		}
	})
	r := sc.Run(ctx)
	c.storeReport(r)
	for _, e := range r.Errors {
		c.logf("Warning: %s", e)
	}
	c.logf("Scan finished in %s: %d listeners (%d exposed), exposure %d/100",
		fmtMs(r.DurationMS), len(r.Listeners), r.ExposedCount, r.Exposure)
	return r, nil
}

func (c *Core) ScanElevated(opts scanner.Options) (*scanner.Report, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("locate executable: %w", err)
	}
	stamp := time.Now().UnixNano()
	out := filepath.Join(os.TempDir(), fmt.Sprintf("exposed-doors-%d.json", stamp))
	optsPath := out + ".opts"
	defer os.Remove(out)
	defer os.Remove(optsPath)
	ob, err := json.Marshal(opts)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(optsPath, ob, 0o644); err != nil {
		return nil, err
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("osascript", "-e", darwinElevateScript(exe, out, optsPath))
	case "linux":
		pkexec, err := exec.LookPath("pkexec")
		if err != nil {
			return nil, errors.New("pkexec is not available; run \"sudo exposed-doors --scan\" in a terminal instead")
		}
		cmd = exec.Command(pkexec, exe, "--scan-json", out, "--options", optsPath)
	case "windows":
		script := fmt.Sprintf("Start-Process -FilePath %s -ArgumentList @('--scan-json', %s, '--options', %s) -Verb RunAs -Wait",
			psQuote(exe), psQuote(`"`+out+`"`), psQuote(`"`+optsPath+`"`))
		cmd = hideWindow(exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script))
	default:
		return nil, errors.New("elevated scans are not supported on this platform")
	}

	c.logf("Requesting elevated scan (system prompt)...")
	c.mu.Lock()
	if c.scanning {
		c.mu.Unlock()
		return nil, errors.New("a scan is already running")
	}
	c.scanning = true
	c.mu.Unlock()
	output, err := cmd.CombinedOutput()
	c.mu.Lock()
	c.scanning = false
	c.mu.Unlock()
	if err != nil {
		msg := strings.TrimSpace(string(output))
		if strings.Contains(msg, "-128") {
			c.logf("Elevated scan cancelled at the system prompt")
			return nil, errors.New("elevated scan cancelled by user")
		}
		c.logf("Elevated scan failed: %v %s", err, msg)
		if msg != "" {
			return nil, fmt.Errorf("elevated scan failed: %s", msg)
		}
		return nil, fmt.Errorf("elevated scan failed: %v", err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		return nil, fmt.Errorf("read elevated result: %w", err)
	}
	var r scanner.Report
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, fmt.Errorf("decode elevated result: %w", err)
	}
	r.Elevated = true
	c.storeReport(&r)
	c.logf("Elevated scan finished: %d listeners (%d exposed), exposure %d/100", len(r.Listeners), r.ExposedCount, r.Exposure)
	return &r, nil
}

func (c *Core) ExportData(kind string) (filename, contentType string, data []byte, err error) {
	c.mu.Lock()
	r := c.report
	c.mu.Unlock()
	if r == nil {
		return "", "", nil, errors.New("there is no report to export yet")
	}
	data, ext, err := r.Export(kind)
	if err != nil {
		return "", "", nil, err
	}
	switch ext {
	case scanner.ExportJSON:
		contentType = "application/json; charset=utf-8"
	case scanner.ExportCSV:
		contentType = "text/csv; charset=utf-8"
	case scanner.ExportHTML:
		contentType = "text/html; charset=utf-8"
	default:
		contentType = "text/plain; charset=utf-8"
	}
	filename = fmt.Sprintf("exposed-doors-%s-%s.%s", sanitize(r.Host.Hostname), r.Timestamp.Format("20060102-150405"), ext)
	return filename, contentType, data, nil
}

func (c *Core) CopyText(kind string) (string, error) {
	c.mu.Lock()
	r := c.report
	c.mu.Unlock()
	if r == nil {
		return "", errors.New("there is no report to copy yet")
	}
	switch kind {
	case scanner.ExportJSON, scanner.ExportCSV, scanner.ExportHTML:
		b, _, err := r.Export(kind)
		if err != nil {
			return "", err
		}
		return string(b), nil
	case "summary":
		return fmt.Sprintf("Exposed Doors v%s | %s | exposure %d/100 (%s) | %d exposed listeners | firewall %s | %s",
			c.version, r.Host.Hostname, r.Exposure, r.Grade, r.ExposedCount, firewallLabel(r), scanner.SiteURL), nil
	default:
		return r.ToText(), nil
	}
}

func (c *Core) ValidateURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" {
		return errors.New("only https links can be opened")
	}
	host := u.Hostname()
	if host != "thehackerwire.com" && host != "github.com" && !strings.HasSuffix(host, ".github.com") && host != "wails.io" {
		return errors.New("link is not on the allow-list")
	}
	return nil
}

func firewallLabel(r *scanner.Report) string {
	if r.Firewall == nil {
		return "not checked"
	}
	return r.Firewall.State
}

func fmtMs(ms int64) string {
	if ms < 1000 {
		return fmt.Sprintf("%dms", ms)
	}
	return fmt.Sprintf("%.1fs", float64(ms)/1000)
}

func sanitize(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
