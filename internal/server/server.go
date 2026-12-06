// Package server provides the local HTTP server: REST API and frontend.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/djlauk/jlpt-prep/internal/content"
	"github.com/djlauk/jlpt-prep/internal/editor"
	"github.com/djlauk/jlpt-prep/internal/events"
	"github.com/djlauk/jlpt-prep/internal/settings"
)

// Host is the only address the server binds to. Never bind to all
// interfaces: there is no authentication.
const Host = "127.0.0.1"

// ModeServer tells the frontend that a backend with full admin is present.
const ModeServer = "server"

const shutdownTimeout = 5 * time.Second

// Info is returned by GET /api/info.
type Info struct {
	Version string `json:"version"`
	DataDir string `json:"dataDir"`
	Mode    string `json:"mode"`
}

// Options configure a Server.
type Options struct {
	Info Info
	// Static is the built frontend. nil serves no frontend (API only).
	Static fs.FS
	// Content holds the loaded sets. nil disables the set and media API.
	Content *content.Store
	// MediaDir is the media folder of the data directory.
	MediaDir string
	// Exams holds the loaded exam structures. nil disables GET /api/exams;
	// with Content set, reload and set lists also cover exam problems.
	Exams *content.ExamStore
	// Words holds the loaded verb and adjective lists. nil disables
	// GET /api/verbs and /api/adjectives; with Content set, reload and set
	// lists also cover their problems.
	Words *content.WordStore
	// Events is the answer log. nil disables the events API.
	Events *events.Log
	// BackupsDir receives the events file on a progress reset. Empty
	// disables the reset.
	BackupsDir string
	// Now is the clock for backup names. nil uses time.Now.
	Now func() time.Time
	// Settings holds the user preferences. nil disables the settings API.
	Settings *settings.Store
	// Editor changes sets and media (admin API). nil disables the admin API.
	Editor *editor.Editor
	Logger *slog.Logger // nil discards
}

// Server serves the API and frontend.
type Server struct {
	info       Info
	log        *slog.Logger
	mux        *http.ServeMux
	content    *content.Store
	exams      *content.ExamStore
	words      *content.WordStore
	mediaDir   string
	events     *events.Log
	backupsDir string
	now        func() time.Time
	settings   *settings.Store
	editor     *editor.Editor
}

// New creates a Server.
func New(opts Options) *Server {
	log := opts.Logger
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	s := &Server{info: opts.Info, log: log, mux: http.NewServeMux(), content: opts.Content, exams: opts.Exams, words: opts.Words, mediaDir: opts.MediaDir,
		events: opts.Events, backupsDir: opts.BackupsDir, now: now, settings: opts.Settings, editor: opts.Editor}
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/info", s.handleInfo)
	if s.content != nil {
		s.mux.HandleFunc("GET /api/sets", s.handleSets)
		s.mux.HandleFunc("GET /api/sets/{id}", s.handleSet)
		s.mux.HandleFunc("POST /api/reload", s.handleReload)
		s.mux.HandleFunc("GET /api/media/{name}", s.handleMedia)
	}
	if s.exams != nil {
		s.mux.HandleFunc("GET /api/exams", s.handleExams)
	}
	if s.words != nil {
		s.mux.HandleFunc("GET /api/verbs", s.handleVerbs)
		s.mux.HandleFunc("GET /api/adjectives", s.handleAdjectives)
	}
	if s.events != nil {
		s.mux.HandleFunc("GET /api/events", s.handleEvents)
		s.mux.HandleFunc("POST /api/events", s.handleAppendEvents)
		s.mux.HandleFunc("GET /api/progress/export", s.handleProgressExport)
		if s.backupsDir != "" {
			s.mux.HandleFunc("POST /api/progress/reset", s.handleProgressReset)
		}
	}
	if s.editor != nil {
		s.routeAdmin()
	}
	if s.settings != nil {
		s.mux.HandleFunc("GET /api/settings", s.handleSettings)
		s.mux.HandleFunc("PUT /api/settings", s.handleSaveSettings)
	}
	s.mux.HandleFunc("/api/", s.handleAPINotFound)
	if opts.Static != nil {
		s.mux.Handle("/", staticHandler(opts.Static))
	}
	return s
}

// Handler returns the root HTTP handler.
func (s *Server) Handler() http.Handler {
	return s.logRequests(s.guard(s.mux))
}

// Listen opens a TCP listener on Host:port. Port 0 picks a free port.
func Listen(port int) (net.Listener, error) {
	addr := net.JoinHostPort(Host, strconv.Itoa(port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("cannot listen on %s (port in use? try --port): %w", addr, err)
	}
	return ln, nil
}

// Serve serves on ln until ctx is cancelled, then shuts down gracefully.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	srv := &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()

	select {
	case err := <-errc:
		return fmt.Errorf("server stopped: %w", err)
	case <-ctx.Done():
	}

	s.log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-errc; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server stopped: %w", err)
	}
	return nil
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleInfo(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.info)
}

func (s *Server) handleAPINotFound(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		s.log.Debug("request", "method", r.Method, "path", r.URL.Path,
			"status", rec.status, "duration", time.Since(start).Round(time.Microsecond))
	})
}

// contentTypes fixes MIME types for frontend files. The OS table is not used
// for these: on Windows it comes from the registry and can be wrong (for
// example text/plain for .js, which breaks module scripts).
var contentTypes = map[string]string{
	".html":  "text/html; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".json":  "application/json",
	".svg":   "image/svg+xml",
	".png":   "image/png",
	".ico":   "image/x-icon",
	".webp":  "image/webp",
	".woff2": "font/woff2",
	".txt":   "text/plain; charset=utf-8",
}

// staticHandler serves the built frontend. The frontend uses hash routing,
// so there is no fallback to index.html for unknown paths. Vite puts
// content-hashed files under assets/, which may be cached forever;
// everything else must be revalidated so updates show up.
func staticHandler(static fs.FS) http.Handler {
	files := http.FileServerFS(static)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ct, ok := contentTypes[path.Ext(r.URL.Path)]; ok {
			w.Header().Set("Content-Type", ct)
		}
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})
}
