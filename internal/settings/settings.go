package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"github.com/thehackerwire/exposed-doors/internal/scanner"
)

const AppName = "exposed-doors"

type Settings struct {
	Theme           string          `json:"theme"`
	Options         scanner.Options `json:"options"`
	AutoRefreshSec  int             `json:"autoRefreshSec"`
	LastExportDir   string          `json:"lastExportDir"`
	ShowConsole     bool            `json:"showConsole"`
	WindowWidth     int             `json:"windowWidth"`
	WindowHeight    int             `json:"windowHeight"`
	WindowMaximised bool            `json:"windowMaximised"`
}

func Default() Settings {
	return Settings{
		Theme:          "dark",
		Options:        scanner.DefaultOptions(),
		AutoRefreshSec: 0,
		ShowConsole:    false,
	}
}

func (s Settings) Sanitised() Settings {
	def := Default()
	if s.Theme != "light" && s.Theme != "dark" {
		s.Theme = def.Theme
	}
	if s.AutoRefreshSec < 0 || s.AutoRefreshSec > 3600 {
		s.AutoRefreshSec = 0
	}
	if s.Options.UPnPTimeoutMs <= 0 || s.Options.UPnPTimeoutMs > 10000 {
		s.Options.UPnPTimeoutMs = def.Options.UPnPTimeoutMs
	}
	if s.WindowWidth < 640 || s.WindowHeight < 480 {
		s.WindowWidth, s.WindowHeight, s.WindowMaximised = 0, 0, false
	}
	return s
}

type Store struct {
	mu        sync.Mutex
	dir       string
	settings  string
	lastScan  string
}

func New() (*Store, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(base, AppName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Store{dir: dir, settings: filepath.Join(dir, "settings.json"), lastScan: filepath.Join(dir, "last-scan.json")}, nil
}

func (s *Store) Dir() string { return s.dir }

func (s *Store) Load() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := Default()
	b, err := os.ReadFile(s.settings)
	if err != nil {
		return out
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return Default()
	}
	return out.Sanitised()
}

func (s *Store) Save(v Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	v = v.Sanitised()
	return writeAtomic(s.settings, v)
}

func (s *Store) LoadReport() *scanner.Report {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := os.ReadFile(s.lastScan)
	if err != nil {
		return nil
	}
	var r scanner.Report
	if err := json.Unmarshal(b, &r); err != nil {
		return nil
	}
	return &r
}

func (s *Store) SaveReport(r *scanner.Report) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r == nil {
		_ = os.Remove(s.lastScan)
		return nil
	}
	return writeAtomic(s.lastScan, r)
}

func writeAtomic(path string, v interface{}) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
