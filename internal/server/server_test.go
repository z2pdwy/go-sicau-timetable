package server

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"

	"tcb/internal/jiaowu"
	"tcb/internal/model"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	return New(jiaowu.NewClient())
}

func TestStaticAssets(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()

	for _, tc := range []struct {
		path string
		want string
	}{
		{"/", "川农课表"},
		{"/style.css", ".timetable-card"},
		{"/app.js", "mergeEntries"},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", tc.path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), tc.want) {
			t.Fatalf("GET %s missing %q", tc.path, tc.want)
		}
	}

	// Direct Jiaowu login UI must be removed
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	body := rec.Body.String()
	if strings.Contains(body, "教务网直连") || strings.Contains(body, "jw-password") {
		t.Fatalf("GET / still contains removed Jiaowu login UI")
	}

	// Removed endpoint must not succeed (returns 404 or 405 from Go ServeMux)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/import/jiaowu", strings.NewReader(`{}`)))
	if rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /api/import/jiaowu = %d, want 404 or 405", rec.Code)
	}
}

func TestUserscriptEndpoint(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()

	req := httptest.NewRequest(http.MethodGet, "/sicau-timetable-importer.user.js", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /sicau-timetable-importer.user.js = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/javascript") {
		t.Fatalf("unexpected Content-Type: %q", ct)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"// ==UserScript==",
		"@match        *://jiaowu.sicau.edu.cn/*",
		"@match        *://webvpn.sicau.edu.cn/*",
		"downloadHtml",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("userscript missing %q", want)
		}
	}
	if strings.Contains(body, "GM_xmlhttpRequest") {
		t.Fatalf("userscript should not request GM_xmlhttpRequest permission")
	}
}

func TestGetTimetableDefaultsAndImportSampleStateless(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/timetable", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/timetable = %d", rec.Code)
	}
	var getResp struct {
		OK      bool                `json:"ok"`
		Data    model.TimetableData `json:"data"`
		Periods []model.Period      `json:"periods"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &getResp); err != nil {
		t.Fatalf("unmarshal /api/timetable: %v", err)
	}
	if !getResp.OK || len(getResp.Periods) != 10 || len(getResp.Data.Courses) != 0 {
		t.Fatalf("unexpected defaults: %+v", getResp)
	}

	// Sample endpoint returns courses without persisting server state
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/import/sample", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/import/sample = %d", rec.Code)
	}
	var res model.ImportResult
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || !res.OK || len(res.Courses) == 0 {
		t.Fatalf("unexpected sample result: %s", rec.Body.String())
	}

	// Server remains stateless
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/timetable", nil))
	_ = json.Unmarshal(rec.Body.Bytes(), &getResp)
	if len(getResp.Data.Courses) != 0 {
		t.Fatalf("expected stateless server to return 0 courses, got %d", len(getResp.Data.Courses))
	}
}

func TestImportHTML_GB2312Multipart(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()

	utf8HTML := `<html><head><meta charset="gb2312"></head><body>
<table><tr><td>时段<td>节次<td>星期一<td>星期二<td>星期三<td>星期四<td>星期五<td>星期六<td>星期日
<tr><td rowspan="2">上午<td>12 节<td>思想道德与法治405202609010202<br>唐刚(2)<br>5-14周<br>成都校区: 4-B608<td><td><td><td><td><td>
<tr><td>34 节<td><td><td><td><td><td><td>
</table></body></html>`

	gbBytes, err := io.ReadAll(transform.NewReader(strings.NewReader(utf8HTML), simplifiedchinese.GB18030.NewEncoder()))
	if err != nil {
		t.Fatalf("encode GB18030: %v", err)
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "timetable.html")
	_, _ = fw.Write(gbBytes)
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/import/html", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("multipart import = %d: %s", rec.Code, rec.Body.String())
	}
	var res model.ImportResult
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !res.OK || len(res.Courses) != 1 || res.Courses[0].Name != "思想道德与法治" || res.Campus != "成都" {
		t.Fatalf("unexpected import result: %+v", res)
	}
}
