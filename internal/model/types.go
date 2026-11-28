package model

// Period represents a single class period in SICAU's daily schedule.
type Period struct {
	Index int    `json:"index"`
	Start string `json:"start"` // HH:mm
	End   string `json:"end"`   // HH:mm
}

// PeriodGroup groups consecutive periods into morning, afternoon, and evening sessions.
type PeriodGroup struct {
	Label string `json:"label"`
	From  int    `json:"from"`
	To    int    `json:"to"`
}

// DefaultPeriods matches SICAU's official 10-period schedule (2026-2027 academic calendar).
var DefaultPeriods = []Period{
	{Index: 1, Start: "08:10", End: "08:55"},
	{Index: 2, Start: "09:05", End: "09:50"},
	{Index: 3, Start: "10:10", End: "10:55"},
	{Index: 4, Start: "11:05", End: "11:50"},
	{Index: 5, Start: "14:20", End: "15:05"},
	{Index: 6, Start: "15:15", End: "16:00"},
	{Index: 7, Start: "16:20", End: "17:05"},
	{Index: 8, Start: "17:15", End: "18:00"},
	{Index: 9, Start: "19:30", End: "20:15"},
	{Index: 10, Start: "20:25", End: "21:10"},
}

// DefaultPeriodGroups defines morning, afternoon, and evening boundaries to prevent merging across breaks.
var DefaultPeriodGroups = []PeriodGroup{
	{Label: "上午", From: 1, To: 4},
	{Label: "下午", From: 5, To: 8},
	{Label: "晚上", From: 9, To: 10},
}

// CourseSlot represents one scheduled weekly meeting block for a course.
type CourseSlot struct {
	ID    string `json:"id"`
	Day   int    `json:"day"`   // 1 = Monday ... 7 = Sunday
	Start int    `json:"start"` // 1-12
	End   int    `json:"end"`   // 1-12
	Weeks []int  `json:"weeks"`
	Room  string `json:"room,omitempty"`
}

// Course represents a course and all its scheduled weekly slots.
type Course struct {
	ID         string       `json:"id"`
	Name       string       `json:"name"`
	Teacher    string       `json:"teacher,omitempty"`
	Room       string       `json:"room,omitempty"`
	ColorIndex int          `json:"colorIndex"`
	Slots      []CourseSlot `json:"slots"`
	Note       string       `json:"note,omitempty"`
}

// TimetableData is the persisted single-semester timetable and term settings.
type TimetableData struct {
	TermName   string   `json:"termName"`
	TermStart  string   `json:"termStart"`  // YYYY-MM-DD (Monday of week 1)
	TotalWeeks int      `json:"totalWeeks"` // 1..30
	Campus     string   `json:"campus"`     // 成都 | 雅安 | 都江堰
	Courses    []Course `json:"courses"`
	UpdatedAt  int64    `json:"updatedAt"`
}

// Step records a diagnostic step during timetable import.
type Step struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
	OK     bool   `json:"ok"`
}

// ImportResult summarizes the outcome of parsing or fetching a timetable.
type ImportResult struct {
	OK             bool     `json:"ok"`
	Message        string   `json:"message"`
	Steps          []Step   `json:"steps"`
	Courses        []Course `json:"courses"`
	SlotCount      int      `json:"slotCount"`
	BookingSkipped int      `json:"bookingSkipped"`
	Campus         string   `json:"campus,omitempty"`
	URL            string   `json:"url,omitempty"`
}
