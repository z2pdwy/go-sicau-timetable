package jiaowu

import (
	"fmt"
	"strings"
	"tcb/internal/model"
	"tcb/internal/parser"
	"unicode/utf8"
)

func buildImportResultFromHTML(html string, steps []model.Step) model.ImportResult {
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
	}
}

// ImportFromHTML parses raw timetable HTML source (UTF-8 string).
func ImportFromHTML(html string) model.ImportResult {
	trimmed := strings.TrimSpace(html)
	count := utf8.RuneCountInString(trimmed)
	steps := []model.Step{
		{
			Title:  "检查输入",
			Detail: fmt.Sprintf("共 %d 个字符", count),
			OK:     count > 0,
		},
	}
	if count == 0 {
		return model.ImportResult{
			OK:      false,
			Message: "请先选择课表文件或粘贴课表源码",
			Steps:   steps,
			Courses: []model.Course{},
		}
	}
	res := buildImportResultFromHTML(trimmed, steps)
	if !res.OK && strings.Contains(res.Message, "页面上没解析出课程") {
		res.Message = strings.Replace(res.Message, "页面上没解析出课程", "没解析出课程", 1) +
			"。确认复制的是课表页面源码，或使用浏览器的「复制课表」抓取"
	}
	return res
}
