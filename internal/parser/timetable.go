package parser

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"tcb/internal/model"
)

// ParsedSlot represents one raw course occurrence extracted from HTML or text.
type ParsedSlot struct {
	Name    string `json:"name"`
	Teacher string `json:"teacher,omitempty"`
	Room    string `json:"room,omitempty"`
	Day     int    `json:"day"`
	Start   int    `json:"start"`
	End     int    `json:"end"`
	Weeks   []int  `json:"weeks"`
	Booking bool   `json:"booking,omitempty"`
}

// ParsedSlotTime represents a time slot within a grouped ParsedCourse.
type ParsedSlotTime struct {
	Day   int    `json:"day"`
	Start int    `json:"start"`
	End   int    `json:"end"`
	Weeks []int  `json:"weeks"`
	Room  string `json:"room,omitempty"`
}

// ParsedCourse groups slots belonging to the same course name + teacher.
type ParsedCourse struct {
	Name    string           `json:"name"`
	Teacher string           `json:"teacher,omitempty"`
	Room    string           `json:"room,omitempty"`
	Booking bool             `json:"booking,omitempty"`
	Slots   []ParsedSlotTime `json:"slots"`
}

var (
	dayKeys       = []string{"星期一", "星期二", "星期三", "星期四", "星期五", "星期六", "星期日"}
	dayKeysShort  = []string{"周一", "周二", "周三", "周四", "周五", "周六", "周日"}
	dayKeysSingle = []string{"一", "二", "三", "四", "五", "六", "日"}

	reCourseKind   = regexp.MustCompile(`(通识必修|通识选修|专业必修|专业选修|专业方向课|公共必修|公共选修|实践教学|必修|选修|限选|任选|军训|实习)$`)
	reParityParen  = regexp.MustCompile(`[（(]\s*([单双])\s*[）)]`)
	reWeekNoise    = regexp.MustCompile(`[第周节]|星期`)
	reWeekSep      = regexp.MustCompile(`[，、]`)
	reWeekRange    = regexp.MustCompile(`(\d{1,2})\s*(?:[-–~至]\s*(\d{1,2}))?`)
	reLooksWeek1   = regexp.MustCompile(`^(第)?\s*\d{1,2}\s*(-{1,2}|–|~|至)?\s*\d{0,2}\s*(周|$)`)
	reLooksWeek2   = regexp.MustCompile(`^[\d,\-\s周单双()（）]+$`)
	reHasDigit     = regexp.MustCompile(`\d`)
	reNonDigit     = regexp.MustCompile(`[^\d]`)
	reMetaParens   = regexp.MustCompile(`\[[^\]]*\]|\([^)]*\)|（[^）]*）|［[^］]*］`)
	reMetaKeywords = regexp.MustCompile(`学时|实验|上机|理论|讲授|实践`)
	reAllSpaces    = regexp.MustCompile(`\s+`)

	reRoom1      = regexp.MustCompile(`[A-Za-z]?\d{1,2}\s*[-－]\s*[A-Za-z]?\d{2,4}`)
	reRoom2      = regexp.MustCompile(`[A-Za-z]?区[A-Za-z]?\d{2,4}`)
	reRoom3      = regexp.MustCompile(`(教|楼|室|馆|场|中心|操场|球场|体育馆|田径|运动场)\s*[A-Za-z]?\d{0,4}`)
	reRoom4      = regexp.MustCompile(`[A-Za-z]{1,2}[-－]?\d{3,4}`)
	reRoomStrict = regexp.MustCompile(`[A-Za-z]?\d{2,4}`)
	reRoomSuffix = regexp.MustCompile(`(实验|理论|概论|原理|设计)$`)

	reTeacherParen = regexp.MustCompile(`[（(]\s*\d+\s*[）)]`)
	reTeacherName  = regexp.MustCompile(`^[\x{4e00}-\x{9fa5}]{2,4}$`)
	reTeacherBad   = regexp.MustCompile(`(校区|教学|实验|楼|室|馆|中心|学院|大学)`)
	reBooking      = regexp.MustCompile(`借用教室|借用|继教院|培训班|讲座|会议|开会|考试安排`)
	reBookingName  = regexp.MustCompile(`(学院|中心|办公室|培训班)$`)

	reMarkerParen = regexp.MustCompile(`^[（(【](单|双)[）)】]$`)
	reMarkerWord  = regexp.MustCompile(`^(单|双)周$`)
	reDashOnly    = regexp.MustCompile(`^[-—─·\s]+$`)
	reLabelPrefix = regexp.MustCompile(`^(任课教师|教师|老师|上课教室|教室|地点|校区)\s*[:：]`)
	reMarkerAny   = regexp.MustCompile(`^[（(]\s*(单|双|单双|全)\s*[）)]$`)
	reHeadCount   = regexp.MustCompile(`^\d+\s*人$`)
	reHoursOnly   = regexp.MustCompile(`^[（(]\s*\d+\s*学时\s*[）)]$`)
	reWeeksOnly   = regexp.MustCompile(`^[\d,，\-\s周单双]+$`)
	reHan         = regexp.MustCompile(`[\x{4e00}-\x{9fa5}]`)
	reCourseCode  = regexp.MustCompile(`[\d_]{8,}`)

	reColonSplit     = regexp.MustCompile(`^([^:：]+)[:：]\s*(.*)$`)
	reTrailingParity = regexp.MustCompile(`[（(]\s*(单|双)\s*[）)]$`)
	reCourseCodeEnd  = regexp.MustCompile(`^(.*?)([\d_]{8,})$`)
	rePeriodLabel    = regexp.MustCompile(`^\d{1,2}([-－]\d{1,2})?\s*节?$`)
	reRoomPureDash   = regexp.MustCompile(`[A-Za-z]?\d{1,2}[-－][A-Za-z]?\d{3,4}`)
	reRoomPrefix     = regexp.MustCompile(`^.*?[:：]\s*`)

	rePageRoomHint  = regexp.MustCompile(`课程表\s*[（(]([^）)]{2,20})[）)]`)
	rePageRoomCheck = regexp.MustCompile(`[-－]\s*[A-Za-z]?\d|\d{3}|教|楼`)
	reFrameComment  = regexp.MustCompile(`<!--frame-->`)

	reTextDay    = regexp.MustCompile(`(?:星期|周)([一二三四五六日天])`)
	reTextPeriod = regexp.MustCompile(`第?\s*(\d{1,2})\s*[-–~至]\s*(\d{1,2})\s*节`)
	reTextWeeks  = regexp.MustCompile(`([\d,\-–~至单双]+)\s*周`)
	reTextRoom   = regexp.MustCompile(`([\x{4e00}-\x{9fa5}A-Za-z0-9]{1,10}(?:教|楼|室|馆)[\x{4e00}-\x{9fa5}A-Za-z0-9\-]*|\d+[-－][A-Za-z]?\d{3,4})`)
	reTextTrail  = regexp.MustCompile(`[（(].*?[）)]$`)
)

// ParseWeeksText parses week expressions like "5-14", "1-8,10-12周(单)", "第3-15周".
func ParseWeeksText(input string) []int {
	text := reParityParen.ReplaceAllString(input, "$1")
	text = reWeekNoise.ReplaceAllString(text, "")
	text = reWeekSep.ReplaceAllString(text, ",")
	text = strings.TrimSpace(text)

	oddOnly := strings.Contains(text, "单")
	evenOnly := strings.Contains(text, "双")

	weekSet := make(map[int]struct{})
	matches := reWeekRange.FindAllStringSubmatch(text, -1)
	for _, m := range matches {
		from, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		to := from
		if m[2] != "" {
			if parsedTo, err := strconv.Atoi(m[2]); err == nil {
				to = parsedTo
			}
		}
		if to > 30 {
			to = 30
		}
		for w := from; w <= to; w++ {
			if w < 1 {
				continue
			}
			if oddOnly && w%2 == 0 {
				continue
			}
			if evenOnly && w%2 == 1 {
				continue
			}
			weekSet[w] = struct{}{}
		}
	}

	weeks := make([]int, 0, len(weekSet))
	for w := range weekSet {
		weeks = append(weeks, w)
	}
	sort.Ints(weeks)
	return weeks
}

func looksLikeWeeks(line string) bool {
	if !reHasDigit.MatchString(line) {
		return false
	}
	return reLooksWeek1.MatchString(line) || reLooksWeek2.MatchString(line)
}

func periodGroupOf(rowText string) (from, to int) {
	for _, g := range model.DefaultPeriodGroups {
		if strings.Contains(rowText, g.Label) {
			return g.From, g.To
		}
	}
	return 1, 12
}

func periodRangeOf(periodText string, groupFrom, groupTo int) (start, end int) {
	digits := reNonDigit.ReplaceAllString(periodText, "")
	inRange := func(n int) bool { return n >= groupFrom && n <= groupTo }
	fallbackEnd := groupFrom + 1
	if fallbackEnd > groupTo {
		fallbackEnd = groupTo
	}

	if digits == "" {
		return groupFrom, fallbackEnd
	}
	if len(digits) == 1 {
		n, _ := strconv.Atoi(digits)
		if inRange(n) {
			return n, n
		}
		return groupFrom, groupFrom
	}
	if len(digits) == 2 {
		d0 := int(digits[0] - '0')
		d1 := int(digits[1] - '0')
		if inRange(d0) && inRange(d1) && d1 == d0+1 {
			return d0, d1
		}
		n, _ := strconv.Atoi(digits)
		if inRange(n) {
			return n, n
		}
		return groupFrom, fallbackEnd
	}
	cut := len(digits) - 2
	a, _ := strconv.Atoi(digits[:cut])
	b, _ := strconv.Atoi(digits[cut:])
	if inRange(a) && inRange(b) && b > a {
		return a, b
	}
	return groupFrom, fallbackEnd
}

type cellInfo struct {
	name    string
	teacher string
	room    string
	weeks   []int
	hasCode bool
}

func stripMetaTokens(line string) string {
	out := reMetaParens.ReplaceAllStringFunc(line, func(m string) string {
		if reMetaKeywords.MatchString(m) {
			return ""
		}
		return m
	})
	out = reAllSpaces.ReplaceAllString(out, " ")
	return strings.TrimSpace(out)
}

func looksLikeRoom(line string) bool {
	return reRoom1.MatchString(line) ||
		reRoom2.MatchString(line) ||
		reRoom3.MatchString(line) ||
		reRoom4.MatchString(line)
}

func looksLikeTeacher(line string) bool {
	plain := strings.TrimSpace(reTeacherParen.ReplaceAllString(line, ""))
	return reTeacherName.MatchString(plain) && !reTeacherBad.MatchString(plain)
}

func looksLikeBooking(text string) bool {
	return reBooking.MatchString(text)
}

func weekMarkersOf(lines []string) string {
	var b strings.Builder
	for _, line := range lines {
		t := reAllSpaces.ReplaceAllString(line, "")
		if m := reMarkerParen.FindStringSubmatch(t); len(m) == 2 {
			b.WriteString(m[1])
			continue
		}
		if reMarkerWord.MatchString(t) {
			if strings.HasPrefix(t, "单") {
				b.WriteString("单")
			} else if strings.HasPrefix(t, "双") {
				b.WriteString("双")
			}
		}
	}
	return b.String()
}

func startsNewCourseLine(line string) bool {
	t := strings.TrimSpace(line)
	if t == "" {
		return false
	}
	if stripMetaTokens(t) == "" || reDashOnly.MatchString(t) {
		return false
	}
	if reLabelPrefix.MatchString(t) {
		return false
	}
	if looksLikeWeeks(t) {
		return false
	}
	if reMarkerAny.MatchString(t) || reHeadCount.MatchString(t) || reHoursOnly.MatchString(t) || reWeeksOnly.MatchString(t) {
		return false
	}
	cjk := len(reHan.FindAllString(t, -1))
	hasCode := reCourseCode.MatchString(t)
	if cjk < 2 && !hasCode {
		return false
	}
	if !hasCode && looksLikeRoom(t) && reRoomStrict.MatchString(t) && !reRoomSuffix.MatchString(t) {
		return false
	}
	return true
}

func splitCourseBlocks(lines []string) [][]string {
	var blocks [][]string
	var cur []string
	sawWeeks := false
	for _, raw := range lines {
		line := strings.TrimSpace(strings.ReplaceAll(raw, "\u00a0", " "))
		if line == "" {
			continue
		}
		if len(cur) > 0 && sawWeeks && startsNewCourseLine(line) {
			blocks = append(blocks, cur)
			cur = nil
			sawWeeks = false
		}
		cur = append(cur, line)
		if looksLikeWeeks(stripMetaTokens(line)) && !(looksLikeRoom(line) && !strings.Contains(line, "周")) {
			sawWeeks = true
		}
	}
	if len(cur) > 0 {
		blocks = append(blocks, cur)
	}
	return blocks
}

func parseCourseBlock(lines []string) *cellInfo {
	cleaned := make([]string, 0, len(lines))
	for _, l := range lines {
		l = strings.TrimSpace(strings.ReplaceAll(l, "\u00a0", " "))
		if l == "" || reHeadCount.MatchString(l) {
			continue
		}
		if reCourseKind.MatchString(l) && len([]rune(l)) <= 8 {
			continue
		}
		cleaned = append(cleaned, l)
	}
	if len(cleaned) == 0 {
		return nil
	}

	merged := make([]string, 0, len(cleaned))
	for i := 0; i < len(cleaned); i++ {
		line := cleaned[i]
		if looksLikeWeeks(line) && i+1 < len(cleaned) && cleaned[i+1] == "周" {
			merged = append(merged, line+"周")
			i++
			continue
		}
		merged = append(merged, line)
	}

	headRaw := ""
	for _, l := range merged {
		if stripMetaTokens(l) != "" && !reDashOnly.MatchString(l) {
			headRaw = l
			break
		}
	}
	if headRaw == "" {
		return nil
	}

	headNoMeta := stripMetaTokens(headRaw)
	colonSplit := reColonSplit.FindStringSubmatch(headNoMeta)
	nameSource := headNoMeta
	if len(colonSplit) >= 2 {
		nameSource = colonSplit[1]
	}
	name := reAllSpaces.ReplaceAllString(nameSource, "")
	name = strings.TrimRight(name, ":：")
	name = reTeacherParen.ReplaceAllString(name, "")
	name = reTrailingParity.ReplaceAllString(name, "")

	hasCode := false
	if cm := reCourseCodeEnd.FindStringSubmatch(name); len(cm) == 3 {
		name = reAllSpaces.ReplaceAllString(cm[1], "")
		hasCode = true
	}
	if len([]rune(name)) < 2 || rePeriodLabel.MatchString(name) {
		return nil
	}

	weeksLineIndex := -1
	for i, l := range merged {
		if (i > 0 || len(colonSplit) > 0) &&
			!(looksLikeRoom(l) && !strings.Contains(l, "周")) &&
			looksLikeWeeks(stripMetaTokens(l)) {
			weeksLineIndex = i
			break
		}
	}

	weeksSource := ""
	if weeksLineIndex >= 0 {
		weeksSource = stripMetaTokens(merged[weeksLineIndex])
	}
	weeksSource += weekMarkersOf(merged)
	var weeks []int
	if weeksSource != "" {
		weeks = ParseWeeksText(weeksSource)
	}

	teacher := ""
	if len(colonSplit) >= 3 && colonSplit[2] != "" {
		teacher = reAllSpaces.ReplaceAllString(colonSplit[2], "")
	}
	room := ""

	for i, rawLine := range merged {
		if i == 0 || i == weeksLineIndex {
			continue
		}
		line := stripMetaTokens(rawLine)
		if line == "" || reMarkerAny.MatchString(line) {
			continue
		}
		if reWeeksOnly.MatchString(line) && !reRoomPureDash.MatchString(line) {
			continue
		}
		if rs := reColonSplit.FindStringSubmatch(line); len(rs) == 3 && looksLikeRoom(rs[2]) {
			if room == "" {
				room = reAllSpaces.ReplaceAllString(rs[2], "")
			}
			continue
		}
		if looksLikeRoom(line) {
			if room == "" {
				r := reRoomPrefix.ReplaceAllString(line, "")
				room = reAllSpaces.ReplaceAllString(r, "")
			}
			continue
		}
		tokens := strings.Fields(line)
		if len(tokens) > 1 && teacher == "" && looksLikeTeacher(tokens[0]) {
			teacher = strings.TrimSpace(tokens[0])
			continue
		}
		if teacher == "" && looksLikeTeacher(line) {
			teacher = strings.TrimSpace(reTeacherParen.ReplaceAllString(line, ""))
		}
	}
	if teacher != "" {
		teacher = reTeacherParen.ReplaceAllString(teacher, "")
	}

	if strings.Contains(headRaw, ":") || strings.Contains(headRaw, "：") {
		hasCode = true
	}

	return &cellInfo{
		name:    name,
		teacher: teacher,
		room:    room,
		weeks:   weeks,
		hasCode: hasCode,
	}
}

func parseCourseCellBlocks(lines []string) []cellInfo {
	cleaned := make([]string, 0, len(lines))
	for _, l := range lines {
		l = strings.TrimSpace(strings.ReplaceAll(l, "\u00a0", " "))
		if l == "" || reHeadCount.MatchString(l) {
			continue
		}
		if reCourseKind.MatchString(l) && len([]rune(l)) <= 8 {
			continue
		}
		cleaned = append(cleaned, l)
	}
	if len(cleaned) == 0 {
		return nil
	}
	var out []cellInfo
	for _, block := range splitCourseBlocks(cleaned) {
		if info := parseCourseBlock(block); info != nil {
			out = append(out, *info)
		}
	}
	return out
}

func pageRoomHint(html string) string {
	m := rePageRoomHint.FindStringSubmatch(html)
	if len(m) < 2 {
		return ""
	}
	val := strings.TrimSpace(m[1])
	if val == "" || !rePageRoomCheck.MatchString(val) {
		return ""
	}
	return val
}

type gridLayout struct {
	grid      [][]HTMLCell
	headerRow int
	dayCols   map[int]int
}

func findGridLayout(grid [][]HTMLCell, previous map[int]int) *gridLayout {
	limit := len(grid)
	if limit > 6 {
		limit = 6
	}
	for r := 0; r < limit; r++ {
		dayMap := make(map[int]int)
		for c, cell := range grid[r] {
			text := reAllSpaces.ReplaceAllString(cell.Text, "")
			idx := -1
			for i, k := range dayKeys {
				if text == k || strings.HasPrefix(text, k) {
					idx = i
					break
				}
			}
			if idx < 0 {
				for i, k := range dayKeysShort {
					if text == k || strings.HasPrefix(text, k) {
						idx = i
						break
					}
				}
			}
			if idx >= 0 {
				dayMap[idx+1] = c
			}
		}
		if len(dayMap) >= 5 {
			return &gridLayout{grid: grid, headerRow: r, dayCols: dayMap}
		}

		singleMap := make(map[int]int)
		type pair struct{ day, col int }
		var cols []pair
		for c, cell := range grid[r] {
			text := reAllSpaces.ReplaceAllString(cell.Text, "")
			for i, k := range dayKeysSingle {
				if text == k {
					singleMap[i+1] = c
					cols = append(cols, pair{day: i + 1, col: c})
					break
				}
			}
		}
		if len(cols) >= 5 {
			sort.Slice(cols, func(i, j int) bool { return cols[i].day < cols[j].day })
			ascending := true
			for i := 1; i < len(cols); i++ {
				if cols[i].col <= cols[i-1].col {
					ascending = false
					break
				}
			}
			if ascending {
				return &gridLayout{grid: grid, headerRow: r, dayCols: singleMap}
			}
		}
	}

	if len(previous) >= 5 && len(grid) >= 2 {
		width := 0
		hasPeriodLabel := false
		for _, row := range grid {
			if len(row) > width {
				width = len(row)
			}
			for _, cell := range row {
				if strings.Contains(cell.Text, "节") {
					hasPeriodLabel = true
				}
			}
		}
		if hasPeriodLabel && width >= len(previous)+1 {
			prevMax := 0
			for _, col := range previous {
				if col > prevMax {
					prevMax = col
				}
			}
			if width == prevMax+1 {
				return &gridLayout{grid: grid, headerRow: -1, dayCols: previous}
			}
			labelCols := width - len(dayKeys)
			if labelCols >= 0 {
				shifted := make(map[int]int, len(dayKeys))
				for d := 1; d <= len(dayKeys); d++ {
					shifted[d] = labelCols + d - 1
				}
				return &gridLayout{grid: grid, headerRow: -1, dayCols: shifted}
			}
		}
	}

	return nil
}

func parseLayoutRows(layout *gridLayout, roomHint string) []ParsedSlot {
	grid := layout.grid
	dayCols := layout.dayCols

	firstDayCol := 100
	days := make([]int, 0, len(dayCols))
	for day, col := range dayCols {
		days = append(days, day)
		if col < firstDayCol {
			firstDayCol = col
		}
	}
	sort.Ints(days)

	var slots []ParsedSlot
	var carried *[2]int
	periods := make([][2]int, len(grid))

	for r := layout.headerRow + 1; r < len(grid); r++ {
		row := grid[r]
		rowParts := make([]string, 0, len(row))
		for _, c := range row {
			if c.Text != "" {
				rowParts = append(rowParts, c.Text)
			}
		}
		rowText := strings.Join(rowParts, " ")
		gFrom, gTo := periodGroupOf(rowText)

		var labelCells []HTMLCell
		for i, c := range row {
			if i < firstDayCol && c.Row == r && strings.TrimSpace(c.Text) != "" {
				labelCells = append(labelCells, c)
			}
		}
		var label *HTMLCell
		for i := range labelCells {
			if strings.Contains(labelCells[i].Text, "节") {
				label = &labelCells[i]
				break
			}
		}
		if label == nil && len(labelCells) > 0 {
			label = &labelCells[len(labelCells)-1]
		}

		var period *[2]int
		if label != nil && reHasDigit.MatchString(label.Text) {
			s, e := periodRangeOf(label.Text, gFrom, gTo)
			period = &[2]int{s, e}
			carried = period
		}

		start, end := gFrom, gFrom+1
		if period != nil {
			start, end = period[0], period[1]
		} else if carried != nil {
			start, end = carried[0], carried[1]
		}

		periods[r] = [2]int{start, end}
	}

	for r := layout.headerRow + 1; r < len(grid); r++ {
		row := grid[r]
		start, end := periods[r][0], periods[r][1]
		for _, day := range days {
			col := dayCols[day]
			if col < 0 || col >= len(row) {
				continue
			}
			cell := row[col]
			if len(cell.Lines) == 0 || cell.Row != r {
				continue
			}
			for _, info := range parseCourseCellBlocks(cell.Lines) {
				booking := looksLikeBooking(cell.Text) || reBookingName.MatchString(info.name)
				room := info.room
				if room == "" {
					room = roomHint
				}
				spanEnd := start + maxInt(1, cell.RowSpan) - 1
				// A single row can represent a pair of periods, e.g. 12节 and 34节.
				last := r + cell.RowSpan - 1
				if cell.RowSpan > 1 && last < len(periods) && periods[last][0] > start {
					spanEnd = periods[last][1]
				}
				spanEnd = max(end, spanEnd)
				slots = append(slots, ParsedSlot{
					Name:    info.name,
					Teacher: info.teacher,
					Room:    room,
					Day:     day,
					Start:   start,
					End:     spanEnd,
					Weeks:   info.weeks,
					Booking: booking,
				})
			}
		}
	}
	return slots
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func scoreTable(grid [][]HTMLCell) int {
	score := 0
	for _, row := range grid {
		for _, cell := range row {
			for _, k := range dayKeys {
				if strings.Contains(cell.Text, k) {
					score += 5
					break
				}
			}
			if strings.Contains(cell.Text, "周") && reHasDigit.MatchString(cell.Text) {
				score += 2
			}
		}
	}
	return score
}

// ParseTimetableHTML extracts timetable slots from SICAU Jiaowu HTML pages.
func ParseTimetableHTML(html string) []ParsedSlot {
	roomHint := pageRoomHint(html)
	tables := ExtractTables(html)

	type scoredGrid struct {
		grid  [][]HTMLCell
		score int
	}
	var candidates []scoredGrid
	for _, t := range tables {
		grid := ParseTable(t)
		if len(grid) < 2 {
			continue
		}
		maxWidth := 0
		for _, row := range grid {
			if len(row) > maxWidth {
				maxWidth = len(row)
			}
		}
		if maxWidth > 10 {
			continue
		}
		candidates = append(candidates, scoredGrid{grid: grid, score: scoreTable(grid)})
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].score > candidates[j].score
	})

	var slots []ParsedSlot
	seen := make(map[string]struct{})
	var prevCols map[int]int

	for _, c := range candidates {
		layout := findGridLayout(c.grid, prevCols)
		if layout == nil {
			continue
		}
		prevCols = layout.dayCols
		for _, slot := range parseLayoutRows(layout, roomHint) {
			key := fmt.Sprintf("%s|%s|%d|%d|%d|%s|%s",
				slot.Name, slot.Teacher, slot.Day, slot.Start, slot.End, intsKey(slot.Weeks), slot.Room)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			slots = append(slots, slot)
		}
	}
	return slots
}

func intsKey(nums []int) string {
	if len(nums) == 0 {
		return ""
	}
	parts := make([]string, len(nums))
	for i, n := range nums {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ",")
}

// ParseTimetableText parses list-style plain-text timetables as a fallback.
func ParseTimetableText(text string) []ParsedCourse {
	dayMap := map[string]int{
		"一": 1, "二": 2, "三": 3, "四": 4, "五": 5, "六": 6, "日": 7, "天": 7,
	}
	byName := make(map[string]*ParsedCourse)
	var order []string

	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		dm := reTextDay.FindStringSubmatch(line)
		if len(dm) < 2 {
			continue
		}
		day := dayMap[dm[1]]
		if day == 0 {
			continue
		}
		start, end := 1, 1
		if pm := reTextPeriod.FindStringSubmatch(line); len(pm) == 3 {
			start, _ = strconv.Atoi(pm[1])
			end, _ = strconv.Atoi(pm[2])
		}
		var weeks []int
		if wm := reTextWeeks.FindStringSubmatch(line); len(wm) >= 2 {
			weeks = ParseWeeksText(wm[1])
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		name := reTextTrail.ReplaceAllString(fields[0], "")
		if len([]rune(name)) < 2 {
			continue
		}
		room := ""
		if rm := reTextRoom.FindStringSubmatch(line); len(rm) >= 2 {
			room = rm[1]
		}
		slot := ParsedSlotTime{Day: day, Start: start, End: end, Weeks: weeks, Room: room}
		if existing, ok := byName[name]; ok {
			existing.Slots = append(existing.Slots, slot)
		} else {
			byName[name] = &ParsedCourse{
				Name:  name,
				Room:  room,
				Slots: []ParsedSlotTime{slot},
			}
			order = append(order, name)
		}
	}

	out := make([]ParsedCourse, 0, len(order))
	for _, name := range order {
		out = append(out, *byName[name])
	}
	return out
}

// ParseTimetableAny tries grid HTML parsing first, then falls back to list-style text parsing.
func ParseTimetableAny(html string) []ParsedSlot {
	fromTable := ParseTimetableHTML(html)
	if len(fromTable) > 0 {
		return fromTable
	}
	textCourses := ParseTimetableText(StripTags(html))
	var out []ParsedSlot
	for _, course := range textCourses {
		for _, slot := range course.Slots {
			room := slot.Room
			if room == "" {
				room = course.Room
			}
			out = append(out, ParsedSlot{
				Name:    course.Name,
				Teacher: course.Teacher,
				Room:    room,
				Day:     slot.Day,
				Start:   slot.Start,
				End:     slot.End,
				Weeks:   slot.Weeks,
			})
		}
	}
	return out
}

// TimetableDiagnostics returns a human-readable summary when no slots can be parsed.
func TimetableDiagnostics(html string) string {
	tables := ExtractTables(html)
	gridCount := 0
	maxDayCols := 0
	for _, t := range tables {
		grid := ParseTable(t)
		if len(grid) <= 2 {
			continue
		}
		gridCount++
		limit := len(grid)
		if limit > 6 {
			limit = 6
		}
		for r := 0; r < limit; r++ {
			count := 0
			for _, cell := range grid[r] {
				text := reAllSpaces.ReplaceAllString(cell.Text, "")
				matched := false
				for _, k := range dayKeys {
					if strings.HasPrefix(text, k) {
						matched = true
						break
					}
				}
				if !matched {
					for _, k := range dayKeysSingle {
						if text == k {
							matched = true
							break
						}
					}
				}
				if matched {
					count++
				}
			}
			if count > maxDayCols {
				maxDayCols = count
			}
		}
	}
	frames := len(reFrameComment.FindAllStringIndex(html, -1))
	diag := fmt.Sprintf("表格 %d 个、课表网格 %d 个、最多星期列 %d 列", len(tables), gridCount, maxDayCols)
	if frames > 0 {
		diag += fmt.Sprintf("、内嵌框架 %d 个", frames)
	}
	return diag
}

// GroupParsedSlots merges flat ParsedSlots sharing name+teacher into ParsedCourses.
func GroupParsedSlots(slots []ParsedSlot) []ParsedCourse {
	byKey := make(map[string]*ParsedCourse)
	var order []string
	for _, slot := range slots {
		key := slot.Name + "|" + slot.Teacher
		item := ParsedSlotTime{
			Day:   slot.Day,
			Start: slot.Start,
			End:   slot.End,
			Weeks: slot.Weeks,
			Room:  slot.Room,
		}
		if existing, ok := byKey[key]; ok {
			existing.Slots = append(existing.Slots, item)
			if existing.Room == "" {
				existing.Room = slot.Room
			}
			existing.Booking = existing.Booking || slot.Booking
		} else {
			byKey[key] = &ParsedCourse{
				Name:    slot.Name,
				Teacher: slot.Teacher,
				Room:    slot.Room,
				Booking: slot.Booking,
				Slots:   []ParsedSlotTime{item},
			}
			order = append(order, key)
		}
	}
	out := make([]ParsedCourse, 0, len(order))
	for _, k := range order {
		out = append(out, *byKey[k])
	}
	return out
}

// ToCourses converts grouped ParsedCourses into model.Course slice, skipping room bookings by default.
func ToCourses(parsed []ParsedCourse, includeBookings bool) (courses []model.Course, skippedBookings int) {
	defaultWeeks := make([]int, 16)
	for i := range defaultWeeks {
		defaultWeeks[i] = i + 1
	}

	idx := 0
	for _, p := range parsed {
		if p.Booking && !includeBookings {
			skippedBookings++
			continue
		}
		courseID := fmt.Sprintf("c-%d", idx+1)
		slots := make([]model.CourseSlot, len(p.Slots))
		for si, s := range p.Slots {
			weeks := s.Weeks
			if len(weeks) == 0 {
				weeks = append([]int(nil), defaultWeeks...)
			}
			room := s.Room
			if room == "" {
				room = p.Room
			}
			slots[si] = model.CourseSlot{
				ID:    fmt.Sprintf("%s-%d", courseID, si+1),
				Day:   s.Day,
				Start: s.Start,
				End:   s.End,
				Weeks: weeks,
				Room:  room,
			}
		}
		courses = append(courses, model.Course{
			ID:         courseID,
			Name:       p.Name,
			Teacher:    p.Teacher,
			Room:       p.Room,
			ColorIndex: idx % 7,
			Slots:      slots,
		})
		idx++
	}
	return courses, skippedBookings
}

// DetectCampus infers the SICAU campus ("雅安" | "成都" | "都江堰") from timetable text.
func DetectCampus(text string) string {
	if text == "" {
		return ""
	}
	campuses := []string{"雅安", "成都", "都江堰"}
	best := ""
	bestCount := 0
	for _, c := range campuses {
		count := strings.Count(text, c+"校区")
		if count > bestCount {
			best = c
			bestCount = count
		}
	}
	return best
}
