package jiaowu

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"tcb/internal/model"
	"tcb/internal/parser"
)

const (
	UserAgent   = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	maxResponse = 10 << 20 // 10 MB
)

// Client parses HTML timetables and fetches public jiaowu.sicau.edu.cn timetable pages.
type Client struct {
	Timeout time.Duration
}

// NewClient constructs a Jiaowu client with a sensible default timeout.
func NewClient() *Client {
	return &Client{Timeout: 15 * time.Second}
}

func (c *Client) newHTTPClient() *http.Client {
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return &http.Client{Timeout: timeout}
}

func doRequest(ctx context.Context, hc *http.Client, targetURL string) (int, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	resp, err := hc.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse))
	if err != nil {
		return resp.StatusCode, "", err
	}
	text := DecodeHTMLBytes(raw, resp.Header.Get("Content-Type"))
	return resp.StatusCode, text, nil
}

func buildImportResultFromHTML(html string, steps []model.Step, sourceURL string) model.ImportResult {
	slots := parser.ParseTimetableAny(html)
	steps = append(steps, model.Step{
		Title:  "解析课表",
		Detail: fmt.Sprintf("识别到 %d 条上课记录", len(slots)),
		OK:     len(slots) > 0,
	})
	if len(slots) == 0 {
		return model.ImportResult{
			OK:      false,
			Message: fmt.Sprintf("页面上没解析出课程（%s）", parser.TimetableDiagnostics(html)),
			Steps:   steps,
			Courses: []model.Course{},
			URL:     sourceURL,
		}
	}
	grouped := parser.GroupParsedSlots(slots)
	courses, skipped := parser.ToCourses(grouped, false)
	if len(courses) == 0 {
		return model.ImportResult{
			OK:             false,
			Message:        "识别到的记录均为教室借用或非课程条目，未生成有效课程",
			Steps:          steps,
			Courses:        []model.Course{},
			BookingSkipped: skipped,
			URL:            sourceURL,
		}
	}
	campus := parser.DetectCampus(html)
	return model.ImportResult{
		OK:             true,
		Message:        fmt.Sprintf("解析成功，共 %d 门课（%d 个时段）", len(courses), len(slots)),
		Steps:          steps,
		Courses:        courses,
		SlotCount:      len(slots),
		BookingSkipped: skipped,
		Campus:         campus,
		URL:            sourceURL,
	}
}

// ImportFromHTML parses raw timetable HTML source (UTF-8 string).
func (c *Client) ImportFromHTML(html string) model.ImportResult {
	trimmed := strings.TrimSpace(html)
	steps := []model.Step{
		{
			Title:  "检查输入",
			Detail: fmt.Sprintf("共 %d 个字符", len([]rune(trimmed))),
			OK:     len([]rune(trimmed)) > 200,
		},
	}
	if len([]rune(trimmed)) <= 200 {
		return model.ImportResult{
			OK:      false,
			Message: "内容太短，请确认复制或上传了完整的课表网页源码",
			Steps:   steps,
			Courses: []model.Course{},
		}
	}
	res := buildImportResultFromHTML(trimmed, steps, "")
	if !res.OK && strings.Contains(res.Message, "页面上没解析出课程") {
		res.Message = strings.Replace(res.Message, "页面上没解析出课程", "没解析出课程", 1) +
			"。确认复制的是课表页面源码，或使用浏览器的「复制当前页脚本」抓取"
	}
	return res
}

// ImportFromURL fetches a public jiaowu.sicau.edu.cn timetable page and parses it.
func (c *Client) ImportFromURL(ctx context.Context, rawURL string) model.ImportResult {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return model.ImportResult{
			OK:      false,
			Message: "请输入教务系统的课表链接",
			Steps:   []model.Step{{Title: "检查链接", Detail: "链接为空", OK: false}},
			Courses: []model.Course{},
		}
	}
	if !strings.HasPrefix(strings.ToLower(trimmed), "http://") && !strings.HasPrefix(strings.ToLower(trimmed), "https://") {
		trimmed = "https://" + trimmed
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || !strings.EqualFold(parsed.Hostname(), "jiaowu.sicau.edu.cn") {
		return model.ImportResult{
			OK:      false,
			Message: "出于安全限制，仅支持 jiaowu.sicau.edu.cn 域名的公开课表链接",
			Steps:   []model.Step{{Title: "检查链接", Detail: "域名必须是 jiaowu.sicau.edu.cn", OK: false}},
			Courses: []model.Course{},
		}
	}

	steps := []model.Step{{Title: "检查链接", Detail: parsed.String(), OK: true}}
	hc := c.newHTTPClient()
	status, text, err := doRequest(ctx, hc, parsed.String())
	if err != nil {
		steps = append(steps, model.Step{Title: "抓取页面", Detail: err.Error(), OK: false})
		return model.ImportResult{
			OK:      false,
			Message: "抓取页面失败，请检查网络连接或学校服务器状态",
			Steps:   steps,
			Courses: []model.Course{},
		}
	}
	steps = append(steps, model.Step{
		Title:  "抓取页面",
		Detail: fmt.Sprintf("HTTP %d，%d 字符", status, len([]rune(text))),
		OK:     status == http.StatusOK,
	})
	if status != http.StatusOK {
		return model.ImportResult{
			OK:      false,
			Message: fmt.Sprintf("页面返回 HTTP %d，无法读取课表", status),
			Steps:   steps,
			Courses: []model.Course{},
		}
	}
	return buildImportResultFromHTML(text, steps, parsed.String())
}
