package jiaowu

import (
	"bytes"
	"io"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

// DecodeHTMLBytes decodes HTML bytes as UTF-8 when valid (e.g. browser-exported UTF-8 HTML
// that still carries a legacy <meta charset="gb2312"> tag), falling back to GB18030/GB2312.
func DecodeHTMLBytes(data []byte, contentType string) string {
	_ = contentType
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})

	if utf8.Valid(data) {
		return string(data)
	}

	decoded, err := io.ReadAll(transform.NewReader(bytes.NewReader(data), simplifiedchinese.GB18030.NewDecoder()))
	if err == nil && utf8.Valid(decoded) {
		return string(decoded)
	}
	return string(data)
}
