package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/thehackerwire/exposed-doors/internal/scanner"
	"github.com/thehackerwire/exposed-doors/internal/settings"
)

const sessionCookieName = "ed_session"

type sseEvent struct {
	name string
	data []byte
}

type sseHub struct {
	mu      sync.Mutex
	clients map[chan sseEvent]struct{}
}

func newSSEHub() *sseHub {
	return &sseHub{clients: make(map[chan sseEvent]struct{})}
}

func (h *sseHub) emit(name string, payload any) {
	b, err := json.Marshal(payload)
	if err != nil {
		return
	}
	ev := sseEvent{name: name, data: b}
	h.mu.Lock()
	for ch := range h.clients {
		select {
		case ch <- ev:
		default:
		}
	}
	h.mu.Unlock()
}

func (h *sseHub) subscribe() (chan sseEvent, func()) {
	ch := make(chan sseEvent, 64)
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		if _, ok := h.clients[ch]; ok {
			delete(h.clients, ch)
			close(ch)
		}
		h.mu.Unlock()
	}
}

func randomToken() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func runWebUI(addr string, openBrowser bool) {
	if addr == "" {
		addr = "127.0.0.1:0"
	}
	token, err := randomToken()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error generating session token:", err)
		os.Exit(1)
	}
	distFS, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error loading embedded UI:", err)
		os.Exit(1)
	}

	hub := newSSEHub()
	core := NewCore(version, hub.emit)
	core.Init()

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error listening on %s: %v\n", addr, err)
		os.Exit(1)
	}

	actualHost, port, _ := net.SplitHostPort(ln.Addr().String())
	allowedHosts := []string{
		net.JoinHostPort("127.0.0.1", port),
		net.JoinHostPort("localhost", port),
		net.JoinHostPort("::1", port),
	}
	if actualHost != "" && actualHost != "127.0.0.1" && actualHost != "::1" && actualHost != "0.0.0.0" && actualHost != "::" {
		allowedHosts = append(allowedHosts, net.JoinHostPort(actualHost, port))
	}

	displayHost := actualHost
	if displayHost == "" || displayHost == "0.0.0.0" || displayHost == "::" {
		displayHost = "127.0.0.1"
	}
	launchURL := fmt.Sprintf("http://%s/?token=%s", net.JoinHostPort(displayHost, port), token)

	srv := &http.Server{
		Handler:           newWebServer(core, distFS, token, hub, allowedHosts),
		ReadHeaderTimeout: 10 * time.Second,
	}

	fmt.Fprintf(os.Stderr, "Exposed Doors v%s UI -> %s\nPress Ctrl+C to stop.\n", version, launchURL)

	if openBrowser {
		go openBrowserURL(launchURL)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		fmt.Fprintln(os.Stderr, "server error:", err)
		os.Exit(1)
	}
}

func newWebServer(core *Core, distFS fs.FS, token string, hub *sseHub, allowedHosts []string) http.Handler {
	if hub == nil {
		hub = newSSEHub()
	}
	allowed := make(map[string]struct{}, len(allowedHosts))
	for _, h := range allowedHosts {
		allowed[strings.ToLower(h)] = struct{}{}
	}
	fileServer := http.FileServer(http.FS(distFS))

	writeJSON := func(w http.ResponseWriter, status int, v any) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	writeErr := func(w http.ResponseWriter, status int, msg string) {
		writeJSON(w, status, map[string]string{"error": msg})
	}
	tokenMatch := func(got string) bool {
		if len(got) != len(token) {
			return false
		}
		return subtle.ConstantTimeCompare([]byte(got), []byte(token)) == 1
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/info", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"mode":      "web",
			"version":   core.Version(),
			"platform":  core.Platform(),
			"configDir": core.ConfigDir(),
		})
	})

	mux.HandleFunc("GET /api/settings", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, core.GetSettings())
	})

	mux.HandleFunc("PUT /api/settings", func(w http.ResponseWriter, r *http.Request) {
		var s settings.Settings
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&s); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid settings payload")
			return
		}
		if err := core.SaveSettings(s); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("GET /api/report", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, core.GetReport())
	})

	mux.HandleFunc("DELETE /api/report", func(w http.ResponseWriter, r *http.Request) {
		core.ClearReport()
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("POST /api/scan", func(w http.ResponseWriter, r *http.Request) {
		opts := scanner.DefaultOptions()
		if r.Body != nil {
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&opts); err != nil {
				writeErr(w, http.StatusBadRequest, "invalid scan options")
				return
			}
		}
		rep, err := core.Scan(r.Context(), opts)
		if err != nil {
			writeErr(w, http.StatusConflict, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, rep)
	})

	mux.HandleFunc("POST /api/scan-elevated", func(w http.ResponseWriter, r *http.Request) {
		opts := scanner.DefaultOptions()
		if r.Body != nil {
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&opts); err != nil {
				writeErr(w, http.StatusBadRequest, "invalid scan options")
				return
			}
		}
		rep, err := core.ScanElevated(opts)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, rep)
	})

	mux.HandleFunc("GET /api/logs", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, core.GetLogs())
	})

	mux.HandleFunc("GET /api/export", func(w http.ResponseWriter, r *http.Request) {
		kind := r.URL.Query().Get("format")
		filename, contentType, data, err := core.ExportData(kind)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	})

	mux.HandleFunc("GET /api/copy", func(w http.ResponseWriter, r *http.Request) {
		kind := r.URL.Query().Get("kind")
		text, err := core.CopyText(kind)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"text": text})
	})

	mux.HandleFunc("GET /api/events", func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			writeErr(w, http.StatusInternalServerError, "streaming unsupported")
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprint(w, ": connected\n\n")
		flusher.Flush()

		ch, unsub := hub.subscribe()
		defer unsub()

		ticker := time.NewTicker(25 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-r.Context().Done():
				return
			case ev := <-ch:
				_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.name, ev.data)
				flusher.Flush()
			case <-ticker.C:
				_, _ = fmt.Fprint(w, ": ping\n\n")
				flusher.Flush()
			}
		}
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		clean := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if clean == "" || clean == "." {
			clean = "index.html"
		}
		if _, err := fs.Stat(distFS, clean); err != nil {
			if strings.Contains(path.Base(clean), ".") {
				http.NotFound(w, r)
				return
			}
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/"
			fileServer.ServeHTTP(w, r2)
			return
		}
		fileServer.ServeHTTP(w, r)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := allowed[strings.ToLower(r.Host)]; !ok {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			u, err := url.Parse(origin)
			if err != nil || u.Scheme != "http" || !strings.EqualFold(u.Host, r.Host) {
				http.Error(w, "forbidden origin", http.StatusForbidden)
				return
			}
		}

		// Exchange ?token= for an HttpOnly SameSite=Strict session cookie and clean the URL.
		if r.URL.Path == "/" && r.Method == http.MethodGet {
			if qtok := r.URL.Query().Get("token"); qtok != "" && tokenMatch(qtok) {
				http.SetCookie(w, &http.Cookie{
					Name:     sessionCookieName,
					Value:    token,
					Path:     "/",
					HttpOnly: true,
					SameSite: http.SameSiteStrictMode,
				})
				http.Redirect(w, r, "/", http.StatusFound)
				return
			}
		}

		authed := false
		if c, err := r.Cookie(sessionCookieName); err == nil && tokenMatch(c.Value) {
			authed = true
		} else if htok := r.Header.Get("X-ED-Token"); tokenMatch(htok) {
			authed = true
		}
		if !authed {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				writeErr(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			http.Error(w, "unauthorized: open the launch URL printed in the terminal", http.StatusForbidden)
			return
		}

		mux.ServeHTTP(w, r)
	})
}

func openBrowserURL(target string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", target)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	_ = cmd.Start()
}
