package utils

import (
	"io"
	"net/mail"
	"strings"
	"testing"
)

func crlf(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }

func parse(t *testing.T, raw string) Email {
	t.Helper()
	e, err := Parse(strings.NewReader(crlf(raw)))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return e
}

func TestParseBase64TextInMultipart(t *testing.T) {
	e := parse(t, `From: a@example.com
To: b@test.com
Subject: test
MIME-Version: 1.0
Content-Type: multipart/mixed; boundary=MIX

--MIX
Content-Type: multipart/alternative; boundary=ALT

--ALT
Content-Type: text/plain; charset=utf-8
Content-Transfer-Encoding: base64

0J/RgNC40LLQtdGCLCDQvNC40YAh
--ALT
Content-Type: text/html; charset=utf-8
Content-Transfer-Encoding: base64

PGI+0J/RgNC40LLQtdGCPC9iPg==
--ALT--
--MIX
Content-Type: text/plain; charset=utf-8; name="report.txt"
Content-Transfer-Encoding: base64
Content-Disposition: attachment; filename="report.txt"

0J7RgtGH0ZHRgg==
--MIX--
`)
	if e.TextBody != "Привет, мир!" {
		t.Errorf("TextBody = %q", e.TextBody)
	}
	if e.HTMLBody != "<b>Привет</b>" {
		t.Errorf("HTMLBody = %q", e.HTMLBody)
	}
	if len(e.Attachments) != 1 {
		t.Fatalf("got %d attachments, want 1", len(e.Attachments))
	}
	at := e.Attachments[0]
	data, _ := io.ReadAll(at.Data)
	if at.Filename != "report.txt" || at.ContentType != "text/plain" || string(data) != "Отчёт" {
		t.Errorf("attachment = %q %q %q", at.Filename, at.ContentType, data)
	}
}

func TestParseDispositionAttachmentWithoutFilename(t *testing.T) {
	e := parse(t, `From: a@example.com
To: b@test.com
Content-Type: multipart/mixed; boundary=MIX

--MIX
Content-Type: text/plain

body
--MIX
Content-Type: text/plain
Content-Disposition: attachment

not body
--MIX--
`)
	if e.TextBody != "body" {
		t.Errorf("TextBody = %q", e.TextBody)
	}
	if len(e.Attachments) != 1 || e.Attachments[0].Filename != "unnamed_attachment" {
		t.Errorf("attachments = %+v", e.Attachments)
	}
}

func TestParseQuotedPrintableAndCharset(t *testing.T) {
	// "Привет" in windows-1251, quoted-printable, single-part message.
	e := parse(t, `From: a@example.com
To: b@test.com
Content-Type: text/plain; charset=windows-1251
Content-Transfer-Encoding: quoted-printable

=CF=F0=E8=E2=E5=F2
`)
	if e.TextBody != "Привет" {
		t.Errorf("TextBody = %q", e.TextBody)
	}
}

func TestParseEncodedHeaders(t *testing.T) {
	e := parse(t, `From: =?windows-1251?B?yu7s7+Dt6P8=?= <info@example.com>
To: b@test.com
Subject: Re: =?UTF-8?B?0J/RgNC40LLQtdGC?= =?UTF-8?B?INC80LjRgA==?=
Content-Type: text/plain

hi
`)
	if e.Subject != "Re: Привет мир" {
		t.Errorf("Subject = %q", e.Subject)
	}
	if len(e.From) != 1 || e.From[0].Name != "Компания" {
		t.Fatalf("From = %+v", e.From)
	}
	if got := FormatAddress(e.From[0]); got != `"Компания" <info@example.com>` {
		t.Errorf("FormatAddress = %q", got)
	}
}

func TestFormatAddress(t *testing.T) {
	if got := FormatAddress(&mail.Address{Address: "a@b.c"}); got != "<a@b.c>" {
		t.Errorf("no name: %q", got)
	}
	if got := FormatAddress(nil); got != "" {
		t.Errorf("nil: %q", got)
	}
}
