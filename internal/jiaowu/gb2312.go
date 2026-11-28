package jiaowu

import (
	"bytes"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

var reMetaCharset = regexp.MustCompile(`(?is)<meta[^>]+charset\s*=\s*["']?\s*([a-z0-9_-]+)`)

// DecodeHTMLBytes decodes HTML bytes as UTF-8 or GB18030/GB2312 depending on headers,
// HTML meta tags, and UTF-8 validity.
func DecodeHTMLBytes(data []byte, contentType string) string {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})

	ct := strings.ToLower(contentType)
	headLen := len(data)
	if headLen > 4096 {
		headLen = 4096
	}
	metaCharset := ""
	if m := reMetaCharset.FindSubmatch(data[:headLen]); len(m) == 2 {
		metaCharset = strings.ToLower(string(m[1]))
	}

	isDeclaredGB := strings.Contains(ct, "gb2312") || strings.Contains(ct, "gbk") || strings.Contains(ct, "gb18030") ||
		strings.Contains(metaCharset, "gb2312") || strings.Contains(metaCharset, "gbk") || strings.Contains(metaCharset, "gb18030")
	isDeclaredUTF8 := strings.Contains(ct, "utf-8") || strings.Contains(ct, "utf8") ||
		metaCharset == "utf-8" || metaCharset == "utf8"

	if isDeclaredUTF8 && utf8.Valid(data) {
		return string(data)
	}
	if !isDeclaredGB && utf8.Valid(data) {
		return string(data)
	}

	decoded, err := io.ReadAll(transform.NewReader(bytes.NewReader(data), simplifiedchinese.GB18030.NewDecoder()))
	if err == nil && utf8.Valid(decoded) {
		return string(decoded)
	}
	return string(data)
}
