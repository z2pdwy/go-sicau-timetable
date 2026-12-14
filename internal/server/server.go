package server

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"tcb/internal/model"
	"tcb/internal/store"
	"tcb/web"
)

// Server only serves assets, calendar defaults and sample data.
type Server struct{ mux *http.ServeMux }

func New() *Server {
	s := &Server{mux: http.NewServeMux()}
	s.routes()
	return s
}

// Handler returns the root http.Handler.
func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /", s.handleIndex)
	s.mux.HandleFunc("GET /style.css", s.serveAsset("style.css", "text/css; charset=utf-8"))
	s.mux.HandleFunc("GET /app.js", s.serveAsset("app.js", "application/javascript; charset=utf-8"))
	s.mux.HandleFunc("GET /sicau-timetable-importer.user.js", s.serveAsset("sicau-timetable-importer.user.js", "application/javascript; charset=utf-8"))

	s.mux.HandleFunc("GET /api/timetable", s.handleGetTimetable)
	s.mux.HandleFunc("GET /parser-worker.js", s.serveAsset("parser-worker.js", "application/javascript; charset=utf-8"))
	s.mux.HandleFunc("GET /wasm_exec.js", s.serveAsset("generated/wasm_exec.js", "application/javascript; charset=utf-8"))
	s.mux.HandleFunc("GET /parser.wasm", s.serveAsset("generated/parser.wasm.gz", "application/wasm"))
	s.mux.HandleFunc("GET /api/import/sample", s.handleImportSample)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	s.serveAsset("index.html", "text/html; charset=utf-8")(w, r)
}

func (s *Server) serveAsset(name, contentType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := fs.ReadFile(web.FS, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "no-cache")
		switch name {
		case "parser-worker.js":
			w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self' 'wasm-unsafe-eval'; connect-src 'none'")
		case "index.html":
			w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'none'; form-action 'none'")
			w.Header().Set("Referrer-Policy", "no-referrer")
		case "generated/parser.wasm.gz":
			w.Header().Set("Vary", "Accept-Encoding")
			if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
				reader, err := gzip.NewReader(bytes.NewReader(data))
				if err != nil {
					http.Error(w, "Invalid parser", 500)
					return
				}
				defer reader.Close()
				_, _ = io.Copy(w, reader)
				return
			}
			w.Header().Set("Content-Encoding", "gzip")
		}
		_, _ = w.Write(data)
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (s *Server) handleGetTimetable(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"data":         store.DefaultData(),
		"periods":      model.DefaultPeriods,
		"periodGroups": model.DefaultPeriodGroups,
		"today":        time.Now().Format("2006-01-02"),
	})
}

func (s *Server) handleImportSample(w http.ResponseWriter, r *http.Request) {
	courses, campus := store.SampleTimetable()
	slotCount := 0
	for _, c := range courses {
		slotCount += len(c.Slots)
	}
	writeJSON(w, http.StatusOK, model.ImportResult{
		OK:        true,
		Message:   fmt.Sprintf("已加载示例课表：共 %d 门课（%d 个时段）", len(courses), slotCount),
		Courses:   courses,
		SlotCount: slotCount,
		Campus:    campus,
	})
}
