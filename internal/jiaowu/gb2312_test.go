package jiaowu

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

func TestDecodeHTMLBytes(t *testing.T) {
	utf8HTML := `<html><meta charset="utf-8"><body>高等数学</body></html>`
	if got := DecodeHTMLBytes([]byte(utf8HTML), "text/html; charset=utf-8"); got != utf8HTML {
		t.Fatalf("UTF-8 decode mismatch: %q", got)
	}

	// Browser-saved UTF-8 HTML that still has a legacy gb2312 meta tag must remain UTF-8
	utf8WithLegacyMeta := `<html><head><meta charset="gb2312"></head><body>思想道德与法治</body></html>`
	if got := DecodeHTMLBytes([]byte(utf8WithLegacyMeta), ""); got != utf8WithLegacyMeta {
		t.Fatalf("UTF-8 with gb2312 meta mismatch: %q", got)
	}

	gbInput := `<html><meta charset="gb2312"><body>思想道德与法治</body></html>`
	gbBytes, err := io.ReadAll(transform.NewReader(strings.NewReader(gbInput), simplifiedchinese.GB18030.NewEncoder()))
	if err != nil {
		t.Fatalf("encode GB18030: %v", err)
	}
	if bytes.Equal(gbBytes, []byte(gbInput)) {
		t.Fatalf("expected GB bytes to differ from UTF-8")
	}
	if got := DecodeHTMLBytes(gbBytes, "text/html; charset=gb2312"); got != gbInput {
		t.Fatalf("GB2312 decode mismatch: got %q, want %q", got, gbInput)
	}
}

func TestImportFromURL_SSRFGuard(t *testing.T) {
	c := NewClient()
	res := c.ImportFromURL(context.Background(), "https://example.com/timetable.html")
	if res.OK {
		t.Fatalf("expected non-sicau host to be rejected")
	}
	if !strings.Contains(res.Message, "jiaowu.sicau.edu.cn") {
		t.Fatalf("unexpected rejection message: %q", res.Message)
	}
}
