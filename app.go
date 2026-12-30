//go:build desktop || dev || production || bindings

package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/thehackerwire/exposed-doors/internal/scanner"
	"github.com/thehackerwire/exposed-doors/internal/settings"
)

type App struct {
	ctx  context.Context
	core *Core
}

func NewApp(version string) *App {
	return &App{core: NewCore(version, nil)}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.core.setEmit(func(event string, data any) {
		if a.ctx != nil {
			wruntime.EventsEmit(a.ctx, event, data)
		}
	})
	a.core.Init()
}

func (a *App) domReady(ctx context.Context) {
	s := a.core.GetSettings()
	if s.WindowWidth > 0 && s.WindowHeight > 0 {
		wruntime.WindowSetSize(ctx, s.WindowWidth, s.WindowHeight)
	}
	if s.WindowMaximised {
		wruntime.WindowMaximise(ctx)
	}
}

func (a *App) beforeClose(ctx context.Context) bool {
	s := a.core.GetSettings()
	if !wruntime.WindowIsMaximised(ctx) {
		s.WindowWidth, s.WindowHeight = wruntime.WindowGetSize(ctx)
	}
	s.WindowMaximised = wruntime.WindowIsMaximised(ctx)
	_ = a.core.SaveSettings(s)
	return false
}

// ---- bound methods ----

func (a *App) GetSettings() settings.Settings {
	return a.core.GetSettings()
}

func (a *App) SaveSettings(s settings.Settings) error {
	return a.core.SaveSettings(s)
}

func (a *App) GetReport() *scanner.Report {
	return a.core.GetReport()
}

func (a *App) ClearReport() {
	a.core.ClearReport()
}

func (a *App) GetLogs() []string {
	return a.core.GetLogs()
}

func (a *App) Version() string   { return a.core.Version() }
func (a *App) Platform() string  { return a.core.Platform() }
func (a *App) ConfigDir() string { return a.core.ConfigDir() }

func (a *App) Scan(opts scanner.Options) (*scanner.Report, error) {
	return a.core.Scan(a.ctx, opts)
}

func (a *App) ScanElevated(opts scanner.Options) (*scanner.Report, error) {
	return a.core.ScanElevated(opts)
}

func (a *App) Export(kind string) (string, error) {
	name, _, data, err := a.core.ExportData(kind)
	if err != nil {
		return "", err
	}
	ext := strings.TrimPrefix(filepath.Ext(name), ".")
	dir := a.core.GetSettings().LastExportDir
	path, err := wruntime.SaveFileDialog(a.ctx, wruntime.SaveDialogOptions{
		Title:            "Export report",
		DefaultFilename:  name,
		DefaultDirectory: dir,
		Filters:          []wruntime.FileFilter{{DisplayName: strings.ToUpper(ext) + " report", Pattern: "*." + ext}},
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
	a.core.setLastExportDir(filepath.Dir(path))
	a.core.logf("Exported %s report to %s", strings.ToUpper(ext), path)
	return path, nil
}

func (a *App) Copy(kind string) error {
	text, err := a.core.CopyText(kind)
	if err != nil {
		return err
	}
	return wruntime.ClipboardSetText(a.ctx, text)
}

func (a *App) PickFolder() (string, error) {
	dir := a.core.GetSettings().LastExportDir
	return wruntime.OpenDirectoryDialog(a.ctx, wruntime.OpenDialogOptions{Title: "Default export folder", DefaultDirectory: dir})
}

func (a *App) OpenURL(raw string) error {
	if err := a.core.ValidateURL(raw); err != nil {
		return err
	}
	wruntime.BrowserOpenURL(a.ctx, raw)
	return nil
}
