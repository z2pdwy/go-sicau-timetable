package parser

import (
	"reflect"
	"testing"
)

func TestParseWeeksText(t *testing.T) {
	cases := []struct {
		in   string
		want []int
	}{
		{"5-14", []int{5, 6, 7, 8, 9, 10, 11, 12, 13, 14}},
		{"第1-6周(单)", []int{1, 3, 5}},
		{"1-6周(双)", []int{2, 4, 6}},
		{"1-3, 5, 7-8周", []int{1, 2, 3, 5, 7, 8}},
	}
	for _, tc := range cases {
		got := ParseWeeksText(tc.in)
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("ParseWeeksText(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestParseTimetableHTML_UnclosedASPAndMultiCourseAndPaginated(t *testing.T) {
	// Deliberately omits closing </td>, </tr>, </table> tags just like SICAU's ASP pages,
	// includes two stacked courses in one cell, a room number like 2-607 (must NOT be mistaken for weeks),
	// a booking row to ignore, and a paginated continuation table for evening periods 9-10.
	html := `
<html><body>
<table border="1">
  <tr>
    <td>时段<td>节次<td>星期一<td>星期二<td>星期三<td>星期四<td>星期五<td>星期六<td>星期日
  <tr>
    <td rowspan="2">上午<td>12 节
    <td>思想道德与法治405202609010202<br>唐刚(2)<br><font color=black>5-14</font> 周<br>174人<br>通识必修<br>成都校区: 4-B608
    <td>高等数学A01020304<br>李华(4)<br>1-16周<br>(单)<br>2-607<hr>大学英语I01020305<br>王芳<br>2-16周<br>(双)<br>4-A208
    <td><td><td><td><td>
  <tr>
    <td>34 节
    <td>思想道德与法治405202609010202<br>唐刚(2)<br>5-14 周<br>成都校区: 4-B608
    <td>借用教室<br>学术讲座<br>3-3周<br>1-101
    <td><td><td><td><td>
</table>
<table border="1">
  <tr>
    <td>910 节
    <td>创新创业基础99887766<br>张敏<br>3-10周<br>科技园B区 C402
    <td><td><td><td><td><td>
  <tr>
    <td>1112 节
    <td><td><td><td><td><td><td>
</body></html>`

	slots := ParseTimetableHTML(html)
	if len(slots) != 6 {
		t.Fatalf("got %d slots, want 6: %+v", len(slots), slots)
	}

	courses, skipped := ToCourses(GroupParsedSlots(slots), false)
	if skipped != 1 {
		t.Fatalf("skipped bookings = %d, want 1", skipped)
	}
	if len(courses) != 4 {
		t.Fatalf("got %d courses, want 4: %+v", len(courses), courses)
	}

	if courses[0].Name != "思想道德与法治" || courses[0].Teacher != "唐刚" || courses[0].Room != "4-B608" {
		t.Fatalf("unexpected first course: %+v", courses[0])
	}
	if len(courses[0].Slots) != 2 || courses[0].Slots[0].Start != 1 || courses[0].Slots[0].End != 2 || courses[0].Slots[1].Start != 3 || courses[0].Slots[1].End != 4 {
		t.Fatalf("unexpected first course slots: %+v", courses[0].Slots)
	}

	// Verify 2-607 was captured as room and NOT confused as weeks 2..607
	math := courses[1]
	if math.Name != "高等数学A" || math.Room != "2-607" {
		t.Fatalf("unexpected math course: %+v", math)
	}
	if !reflect.DeepEqual(math.Slots[0].Weeks, []int{1, 3, 5, 7, 9, 11, 13, 15}) {
		t.Fatalf("math odd weeks = %v", math.Slots[0].Weeks)
	}

	eng := courses[2]
	if eng.Name != "大学英语I" || eng.Room != "4-A208" {
		t.Fatalf("unexpected eng course: %+v", eng)
	}
	if !reflect.DeepEqual(eng.Slots[0].Weeks, []int{2, 4, 6, 8, 10, 12, 14, 16}) {
		t.Fatalf("eng even weeks = %v", eng.Slots[0].Weeks)
	}

	// Verify evening continuation table parsed as period 9-10
	eve := courses[3]
	if eve.Name != "创新创业基础" || eve.Slots[0].Start != 9 || eve.Slots[0].End != 10 {
		t.Fatalf("unexpected evening course: %+v", eve)
	}

	if campus := DetectCampus(html); campus != "成都" {
		t.Fatalf("DetectCampus = %q, want 成都", campus)
	}
}

func TestParseTimetableAny_TextFallback(t *testing.T) {
	html := `<div>高等数学 张三 1-16周 星期一 第1-2节 1-101</div>`
	slots := ParseTimetableAny(html)
	if len(slots) != 1 {
		t.Fatalf("got %d slots, want 1", len(slots))
	}
	if slots[0].Name != "高等数学" || slots[0].Day != 1 || slots[0].Start != 1 || slots[0].End != 2 || slots[0].Room != "1-101" {
		t.Fatalf("unexpected slot: %+v", slots[0])
	}
}

func TestMergedPeriodPairs(t *testing.T) {
	slots := ParseTimetableHTML(`<table>
    <tr><td>节次</td><td>星期一</td><td>星期二</td><td>星期三</td><td>星期四</td><td>星期五</td></tr>
    <tr><td>12节</td><td rowspan="2">高等数学01020304<br>李华<br>1-16周<br>2-607</td><td></td><td></td><td></td><td></td></tr>
    <tr><td>34节</td><td></td><td></td><td></td><td></td></tr></table>`)
	if len(slots) != 1 || slots[0].Start != 1 || slots[0].End != 4 || slots[0].Day != 1 {
		t.Fatalf("merged periods: %+v", slots)
	}
}
