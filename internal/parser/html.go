package parser

import (
	"regexp"
	"strconv"
	"strings"
)

// HTMLCell represents a single cell in a parsed HTML table grid.
type HTMLCell struct {
	Lines   []string
	Text    string
	Row     int
	Col     int
	RowSpan int
	ColSpan int
}

// Link represents an anchor tag extracted from HTML.
type Link struct {
	Href string
	Text string
}

var (
	namedEntities = map[string]string{
		"nbsp":   " ",
		"amp":    "&",
		"lt":     "<",
		"gt":     ">",
		"quot":   "\"",
		"apos":   "'",
		"ldquo":  "“",
		"rdquo":  "”",
		"hellip": "…",
	}

	reNamedEntity = regexp.MustCompile(`&([a-zA-Z]+);`)
	reDecEntity   = regexp.MustCompile(`&#(\d+);`)
	reHexEntity   = regexp.MustCompile(`(?i)&#x([0-9a-f]+);`)

	reBreakTag   = regexp.MustCompile(`(?i)<br\s*/?>|<hr\b[^>]*>|</(?:td|th|tr|div|p|li|h\d)>`)
	reAnyTag     = regexp.MustCompile(`<[^>]*>`)
	reSpaces     = regexp.MustCompile(`[ \t]+`)
	reTableOpen  = regexp.MustCompile(`(?i)<table\b[^>]*>`)
	reTableTag   = regexp.MustCompile(`(?i)</?table\b[^>]*>`)
	reTableCheck = regexp.MustCompile(`(?i)<table\b`)
	reRowOpen    = regexp.MustCompile(`(?i)<tr\b[^>]*>`)
	reCellOpen   = regexp.MustCompile(`(?i)<(td|th)\b([^>]*)>`)
	reLink       = regexp.MustCompile(`(?is)<a\b[^>]*href\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))[^>]*>(.*?)</a>`)
)

// DecodeEntities decodes common named and numeric HTML entities.
func DecodeEntities(input string) string {
	out := reNamedEntity.ReplaceAllStringFunc(input, func(m string) string {
		name := strings.ToLower(m[1 : len(m)-1])
		if v, ok := namedEntities[name]; ok {
			return v
		}
		return m
	})
	out = reDecEntity.ReplaceAllStringFunc(out, func(m string) string {
		code, err := strconv.Atoi(m[2 : len(m)-1])
		if err != nil || code <= 0 {
			return m
		}
		return string(rune(code))
	})
	out = reHexEntity.ReplaceAllStringFunc(out, func(m string) string {
		code, err := strconv.ParseInt(m[3:len(m)-1], 16, 32)
		if err != nil || code <= 0 {
			return m
		}
		return string(rune(code))
	})
	return out
}

// HTMLToLines converts an HTML fragment into trimmed non-empty text lines,
// treating <br>, <hr>, and closing block tags as line breaks.
func HTMLToLines(fragment string) []string {
	withBreaks := reBreakTag.ReplaceAllString(fragment, "\n")
	stripped := reAnyTag.ReplaceAllString(withBreaks, "")
	decoded := DecodeEntities(stripped)
	rawLines := strings.Split(decoded, "\n")
	lines := make([]string, 0, len(rawLines))
	for _, line := range rawLines {
		line = strings.ReplaceAll(line, "\u00a0", " ")
		line = reSpaces.ReplaceAllString(line, " ")
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// StripTags flattens an HTML fragment into a single space-joined string.
func StripTags(fragment string) string {
	return strings.Join(HTMLToLines(fragment), " ")
}

// ExtractTables splits HTML by opening <table> tags so unclosed ASP tables still parse.
func ExtractTables(html string) []string {
	parts := reTableOpen.Split(html, -1)
	if len(parts) <= 1 {
		return nil
	}
	out := make([]string, 0, len(parts)-1)
	for _, part := range parts[1:] {
		if loc := reTableCheck.FindStringIndex(part); loc != nil {
			out = append(out, part[:loc[0]])
		} else {
			out = append(out, part)
		}
	}
	return out
}

func attrNumber(attrs, name string) int {
	re := regexp.MustCompile(`(?i)\b` + name + `\s*=\s*["']?(\d+)`)
	m := re.FindStringSubmatch(attrs)
	if len(m) < 2 {
		return 1
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || n < 1 {
		return 1
	}
	return n
}

// ParseTable parses a single table segment into a rectangular 2D grid, expanding rowspan/colspan.
func ParseTable(tableHTML string) [][]HTMLCell {
	scope := reTableTag.ReplaceAllString(tableHTML, "")
	rowsHTML := reRowOpen.Split(scope, -1)
	if len(rowsHTML) <= 1 {
		return nil
	}
	rowsHTML = rowsHTML[1:]
	if len(rowsHTML) > 4096 {
		return nil
	}

	grid := make([][]*HTMLCell, 0, len(rowsHTML))
	ensureCell := func(r, c int) {
		for len(grid) <= r {
			grid = append(grid, nil)
		}
		for len(grid[r]) <= c {
			grid[r] = append(grid[r], nil)
		}
	}

	for rowIndex, rowHTML := range rowsHTML {
		ensureCell(rowIndex, 0)
		row := rowHTML
		if loc := reTableCheck.FindStringIndex(rowHTML); loc != nil {
			row = rowHTML[:loc[0]]
		}

		matches := reCellOpen.FindAllStringSubmatchIndex(row, -1)
		col := 0
		for i, m := range matches {
			cellStart := m[1]
			cellEnd := len(row)
			if i+1 < len(matches) {
				cellEnd = matches[i+1][0]
			}
			attrs := ""
			if m[4] >= 0 && m[5] >= 0 {
				attrs = row[m[4]:m[5]]
			}
			cellHTML := row[cellStart:cellEnd]

			for col < len(grid[rowIndex]) && grid[rowIndex][col] != nil {
				col++
			}
			rowSpan := attrNumber(attrs, "rowspan")
			colSpan := attrNumber(attrs, "colspan")
			// Bound grid expansion in browsers with limited memory.
			if rowSpan > 4096 || colSpan > 256 || col+colSpan > 256 || rowIndex+rowSpan > 4096 {
				return nil
			}
			lines := HTMLToLines(cellHTML)
			cell := &HTMLCell{
				Lines:   lines,
				Text:    strings.Join(lines, " "),
				Row:     rowIndex,
				Col:     col,
				RowSpan: rowSpan,
				ColSpan: colSpan,
			}
			for r := rowIndex; r < rowIndex+rowSpan; r++ {
				for c := col; c < col+colSpan; c++ {
					ensureCell(r, c)
					grid[r][c] = cell
				}
			}
			col += colSpan
		}
	}

	width := 0
	for _, row := range grid {
		if len(row) > width {
			width = len(row)
		}
	}

	if width*len(grid) > 100000 {
		return nil
	}
	result := make([][]HTMLCell, len(grid))
	for r, row := range grid {
		line := make([]HTMLCell, width)
		for c := 0; c < width; c++ {
			if c < len(row) && row[c] != nil {
				line[c] = *row[c]
			} else {
				line[c] = HTMLCell{Row: r, Col: c, RowSpan: 1, ColSpan: 1}
			}
		}
		result[r] = line
	}
	return result
}

// ExtractLinks extracts href and anchor text from HTML.
func ExtractLinks(html string) []Link {
	matches := reLink.FindAllStringSubmatch(html, -1)
	out := make([]Link, 0, len(matches))
	for _, m := range matches {
		href := m[1]
		if href == "" {
			href = m[2]
		}
		if href == "" {
			href = m[3]
		}
		out = append(out, Link{
			Href: strings.TrimSpace(href),
			Text: StripTags(m[4]),
		})
	}
	return out
}
