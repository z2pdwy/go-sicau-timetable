package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"tcb/internal/jiaowu"
	"tcb/internal/model"
	"tcb/internal/store"
	"tcb/web"
)

const maxImportBytes = 10 << 20 // 10 MB

// Server handles stateless timetable import APIs and serves the embedded Web UI.
type Server struct {
	client *jiaowu.Client
	mux    *http.ServeMux
}

// New constructs a stateless Server with all routes registered.
func New(client *jiaowu.Client) *Server {
	if client == nil {
		client = jiaowu.NewClient()
	}
	s := &Server{
		client: client,
		mux:    http.NewServeMux(),
	}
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

	s.mux.HandleFunc("POST /api/import/html", s.handleImportHTML)
	s.mux.HandleFunc("POST /api/import/url", s.handleImportURL)
	s.mux.HandleFunc("POST /api/import/sample", s.handleImportSample)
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
		_, _ = w.Write(data)
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func readJSONBody(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxImportBytes)
	dec := json.NewDecoder(r.Body)
	return dec.Decode(dst)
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

func (s *Server) handleImportHTML(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxImportBytes)
	ct := strings.ToLower(r.Header.Get("Content-Type"))

	var htmlText string

	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(maxImportBytes); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{"ok": false, "message": "上传文件不能超过 10 MB"})
				return
			}
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "读取上传表单失败"})
			return
		}
		file, _, err := r.FormFile("file")
		if err != nil {
			htmlText = r.FormValue("html")
		} else {
			defer file.Close()
			raw, readErr := io.ReadAll(io.LimitReader(file, maxImportBytes))
			if readErr != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "读取上传文件失败"})
				return
			}
			htmlText = jiaowu.DecodeHTMLBytes(raw, "")
		}
	} else {
		var req struct {
			HTML string `json:"html"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "请求 JSON 格式错误"})
			return
		}
		htmlText = req.HTML
	}

	writeJSON(w, http.StatusOK, s.client.ImportFromHTML(htmlText))
}

func (s *Server) handleImportURL(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}
	if err := readJSONBody(w, r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "请求格式错误"})
		return
	}
	writeJSON(w, http.StatusOK, s.client.ImportFromURL(r.Context(), req.URL))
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
