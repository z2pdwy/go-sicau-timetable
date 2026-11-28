package store

import (
	"time"
	"tcb/internal/model"
)

// DefaultData returns the default semester metadata and an empty course list.
func DefaultData() model.TimetableData {
	return model.TimetableData{
		TermName:   "2026-2027 学年第一学期",
		TermStart:  "2026-09-07",
		TotalWeeks: 20,
		Campus:     "成都",
		Courses:    []model.Course{},
		UpdatedAt:  time.Now().Unix(),
	}
}

func seqWeeks(from, to, step int) []int {
	var out []int
	for w := from; w <= to; w += step {
		out = append(out, w)
	}
	return out
}

// SampleTimetable returns a realistic SICAU timetable showcasing consecutive-period merging,
// single/even week parity, multi-slot courses, and evening classes.
func SampleTimetable() ([]model.Course, string) {
	courses := []model.Course{
		{
			ID:         "sample-1",
			Name:       "动物解剖学与组织胚胎学",
			Teacher:    "陈正礼",
			Room:       "4-B302",
			ColorIndex: 0,
			Slots: []model.CourseSlot{
				{ID: "sample-1-1", Day: 1, Start: 1, End: 2, Weeks: seqWeeks(1, 16, 1), Room: "4-B302"},
				{ID: "sample-1-2", Day: 1, Start: 3, End: 4, Weeks: seqWeeks(1, 16, 1), Room: "4-B302"},
				{ID: "sample-1-3", Day: 3, Start: 5, End: 6, Weeks: seqWeeks(1, 16, 1), Room: "动医实验楼 204"},
			},
		},
		{
			ID:         "sample-2",
			Name:       "无机及分析化学",
			Teacher:    "刘敏",
			Room:       "4-A105",
			ColorIndex: 1,
			Slots: []model.CourseSlot{
				{ID: "sample-2-1", Day: 2, Start: 1, End: 2, Weeks: seqWeeks(1, 16, 1), Room: "4-A105"},
				{ID: "sample-2-2", Day: 4, Start: 3, End: 4, Weeks: seqWeeks(1, 16, 1), Room: "4-A105"},
			},
		},
		{
			ID:         "sample-3",
			Name:       "思想道德与法治",
			Teacher:    "唐刚",
			Room:       "4-B608",
			ColorIndex: 2,
			Slots: []model.CourseSlot{
				{ID: "sample-3-1", Day: 2, Start: 3, End: 4, Weeks: seqWeeks(5, 14, 1), Room: "4-B608"},
			},
		},
		{
			ID:         "sample-4",
			Name:       "高等数学C",
			Teacher:    "周强",
			Room:       "4-A208",
			ColorIndex: 3,
			Slots: []model.CourseSlot{
				{ID: "sample-4-1", Day: 1, Start: 5, End: 6, Weeks: seqWeeks(1, 15, 2), Room: "4-A208"},
				{ID: "sample-4-2", Day: 5, Start: 1, End: 2, Weeks: seqWeeks(1, 16, 1), Room: "4-A208"},
			},
		},
		{
			ID:         "sample-5",
			Name:       "大学英语I",
			Teacher:    "王芳",
			Room:       "2-407",
			ColorIndex: 4,
			Slots: []model.CourseSlot{
				{ID: "sample-5-1", Day: 1, Start: 5, End: 6, Weeks: seqWeeks(2, 16, 2), Room: "2-407"},
				{ID: "sample-5-2", Day: 4, Start: 1, End: 2, Weeks: seqWeeks(1, 16, 1), Room: "2-407"},
			},
		},
		{
			ID:         "sample-6",
			Name:       "大学体育（网球）",
			Teacher:    "李磊",
			Room:       "网球场 2",
			ColorIndex: 5,
			Slots: []model.CourseSlot{
				{ID: "sample-6-1", Day: 3, Start: 7, End: 8, Weeks: seqWeeks(1, 16, 1), Room: "网球场 2"},
			},
		},
		{
			ID:         "sample-7",
			Name:       "农业生物信息导论",
			Teacher:    "张敏",
			Room:       "科技园B区 C402",
			ColorIndex: 6,
			Slots: []model.CourseSlot{
				{ID: "sample-7-1", Day: 4, Start: 9, End: 10, Weeks: seqWeeks(3, 14, 1), Room: "科技园B区 C402"},
			},
		},
	}
	return courses, "成都"
}
