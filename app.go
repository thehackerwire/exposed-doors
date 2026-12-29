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

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/thehackerwire/exposed-doors/internal/scanner"
	"github.com/thehackerwire/exposed-doors/internal/settings"
)

const (
	EventProgress = "scan:progress"
	EventLog      = "app:log"
	maxLogs       = 400
)

type App struct {
	ctx      context.Context
	store    *settings.Store
	mu       sync.Mutex
	settings settings.Settings
	report   *scanner.Report
	scanning bool
	logs     []string
	version  string
}

func NewApp(version string) *App {
	return &App{version: version, logs: []string{}}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if st, err := settings.New(); err == nil {
		a.store = st
		a.settings = st.Load()
		a.report = st.LoadReport()
		a.logf("Settings loaded from %s", st.Dir())
		if a.report != nil {
			a.logf("Previous scan restored (%s)", a.report.Timestamp.Format("2006-01-02 15:04"))
		}
	} else {
		a.settings = settings.Default()
		a.logf("Settings storage unavailable: %v", err)
	}
}

func (a *App) domReady(ctx context.Context) {
	a.mu.Lock()
	s := a.settings
	a.mu.Unlock()
	if s.WindowWidth > 0 && s.WindowHeight > 0 {
		wruntime.WindowSetSize(ctx, s.WindowWidth, s.WindowHeight)
	}
	if s.WindowMaximised {
		wruntime.WindowMaximise(ctx)
	}
}

func (a *App) beforeClose(ctx context.Context) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.store != nil {
		if !wruntime.WindowIsMaximised(ctx) {
			a.settings.WindowWidth, a.settings.WindowHeight = wruntime.WindowGetSize(ctx)
		}
		a.settings.WindowMaximised = wruntime.WindowIsMaximised(ctx)
		_ = a.store.Save(a.settings)
	}
	return false
}

func (a *App) logf(format string, args ...interface{}) {
	line := time.Now().Format("15:04:05") + "  " + fmt.Sprintf(format, args...)
	a.mu.Lock()
	a.logs = append(a.logs, line)
	if len(a.logs) > maxLogs {
		a.logs = a.logs[len(a.logs)-maxLogs:]
	}
	a.mu.Unlock()
	if a.ctx != nil {
		wruntime.EventsEmit(a.ctx, EventLog, line)
	}
}

func (a *App) storeReport(r *scanner.Report) {
	a.mu.Lock()
	a.report = r
	st := a.store
	a.mu.Unlock()
	if st != nil {
		_ = st.SaveReport(r)
	}
}

// ---- bound methods ----

func (a *App) GetSettings() settings.Settings {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings
}

func (a *App) SaveSettings(s settings.Settings) error {
	s = s.Sanitised()
	a.mu.Lock()
	a.settings = s
	st := a.store
	a.mu.Unlock()
	a.logf("Settings saved")
	if st != nil {
		return st.Save(s)
	}
	return nil
}

func (a *App) GetReport() *scanner.Report {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.report
}

func (a *App) ClearReport() {
	a.storeReport(nil)
	a.logf("Report cleared")
}

func (a *App) GetLogs() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]string, len(a.logs))
	copy(out, a.logs)
	return out
}

func (a *App) Version() string  { return a.version }
func (a *App) Platform() string { return runtime.GOOS + "/" + runtime.GOARCH }
func (a *App) ConfigDir() string {
	if a.store != nil {
		return a.store.Dir()
	}
	return ""
}

func (a *App) Scan(opts scanner.Options) (*scanner.Report, error) {
	a.mu.Lock()
	if a.scanning {
		a.mu.Unlock()
		return nil, errors.New("a scan is already running")
	}
	a.scanning = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.scanning = false
		a.mu.Unlock()
	}()

	a.logf("Scan started on %s", opts.Summary())
	sc := scanner.New(opts, a.version, func(p scanner.Progress) {
		if a.ctx != nil {
			wruntime.EventsEmit(a.ctx, EventProgress, p)
		}
	})
	r := sc.Run(a.ctx)
	a.storeReport(r)
	for _, e := range r.Errors {
		a.logf("Warning: %s", e)
	}
	a.logf("Scan finished in %s: %d listeners (%d exposed), exposure %d/100",
		fmtMs(r.DurationMS), len(r.Listeners), r.ExposedCount, r.Exposure)
	return r, nil
}

func (a *App) ScanElevated(opts scanner.Options) (*scanner.Report, error) {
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

	a.logf("Requesting elevated scan (system prompt)...")
	a.mu.Lock()
	a.scanning = true
	a.mu.Unlock()
	output, err := cmd.CombinedOutput()
	a.mu.Lock()
	a.scanning = false
	a.mu.Unlock()
	if err != nil {
		msg := strings.TrimSpace(string(output))
		if strings.Contains(msg, "-128") {
			a.logf("Elevated scan cancelled at the system prompt")
			return nil, errors.New("elevated scan cancelled by user")
		}
		a.logf("Elevated scan failed: %v %s", err, msg)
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
	a.storeReport(&r)
	a.logf("Elevated scan finished: %d listeners (%d exposed), exposure %d/100", len(r.Listeners), r.ExposedCount, r.Exposure)
	return &r, nil
}

func (a *App) Export(kind string) (string, error) {
	a.mu.Lock()
	r := a.report
	dir := a.settings.LastExportDir
	a.mu.Unlock()
	if r == nil {
		return "", errors.New("there is no report to export yet")
	}
	data, ext, err := r.Export(kind)
	if err != nil {
		return "", err
	}
	name := fmt.Sprintf("exposed-doors-%s-%s.%s", sanitize(r.Host.Hostname), r.Timestamp.Format("20060102-150405"), ext)
	path, err := wruntime.SaveFileDialog(a.ctx, wruntime.SaveDialogOptions{
		Title:            "Export report",
		DefaultFilename:  name,
		DefaultDirectory: dir,
		Filters: []wruntime.FileFilter{{DisplayName: strings.ToUpper(ext) + " report", Pattern: "*." + ext}},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", fmt.Errorf("write report: %w", err)
	}
	a.mu.Lock()
	a.settings.LastExportDir = filepath.Dir(path)
	s := a.settings
	a.mu.Unlock()
	if a.store != nil {
		_ = a.store.Save(s)
	}
	a.logf("Exported %s report to %s", strings.ToUpper(ext), path)
	return path, nil
}

func (a *App) Copy(kind string) error {
	a.mu.Lock()
	r := a.report
	a.mu.Unlock()
	if r == nil {
		return errors.New("there is no report to copy yet")
	}
	var text string
	switch kind {
	case scanner.ExportJSON, scanner.ExportCSV, scanner.ExportHTML:
		b, _, err := r.Export(kind)
		if err != nil {
			return err
		}
		text = string(b)
	case "summary":
		text = fmt.Sprintf("Exposed Doors v%s | %s | exposure %d/100 (%s) | %d exposed listeners | firewall %s | %s",
			a.version, r.Host.Hostname, r.Exposure, r.Grade, r.ExposedCount, firewallLabel(r), scanner.SiteURL)
	default:
		text = r.ToText()
	}
	return wruntime.ClipboardSetText(a.ctx, text)
}

func (a *App) PickFolder() (string, error) {
	a.mu.Lock()
	dir := a.settings.LastExportDir
	a.mu.Unlock()
	return wruntime.OpenDirectoryDialog(a.ctx, wruntime.OpenDialogOptions{Title: "Default export folder", DefaultDirectory: dir})
}

func (a *App) OpenURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" {
		return errors.New("only https links can be opened")
	}
	host := u.Hostname()
	if host != "thehackerwire.com" && host != "github.com" && !strings.HasSuffix(host, ".github.com") && host != "wails.io" {
		return errors.New("link is not on the allow-list")
	}
	wruntime.BrowserOpenURL(a.ctx, raw)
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

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func darwinElevateScript(exe, out, optsPath string) string {
	shellCmd := exe + " --scan-json " + shellQuote(out) + " --options " + shellQuote(optsPath)
	return fmt.Sprintf("do shell script %s with administrator privileges", appleScriptString(shellCmd))
}

func appleScriptString(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
}

func psQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}
