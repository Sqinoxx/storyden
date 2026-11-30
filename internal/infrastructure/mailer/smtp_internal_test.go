package mailer

import (
	"bytes"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
	"testing"
	"time"
)

func TestUseImplicitTLS(t *testing.T) {
	if !useImplicitTLS(465) {
		t.Fatalf("expected implicit TLS on port 465")
	}

	if useImplicitTLS(587) {
		t.Fatalf("expected STARTTLS on non-implicit TLS ports")
	}
}

func TestSMTPServerAddress(t *testing.T) {
	if got := smtpServerAddress("smtp.example.com", 587); got != "smtp.example.com:587" {
		t.Fatalf("unexpected hostname address, got %q", got)
	}

	if got := smtpServerAddress("2001:db8::1", 587); got != "[2001:db8::1]:587" {
		t.Fatalf("unexpected IPv6 address, got %q", got)
	}
}

func TestBuildMessageIsRFCCompliant(t *testing.T) {
	longLine := strings.Repeat("ä", 600)
	raw := buildMessage(
		"Forum <noreply@example.com>",
		"martin@uni-regensburg.de",
		"Bestätige deine E-Mail",
		Content{HTML: "<p>" + longLine + "</p>\n<p>zwei</p>", Plain: "Hallo\nWelt"},
		"noreply@example.com",
		time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC),
	)

	for i := 0; i < len(raw); i++ {
		if raw[i] == '\n' && (i == 0 || raw[i-1] != '\r') {
			t.Fatalf("bare LF at offset %d", i)
		}
		if raw[i] > 127 {
			t.Fatalf("non-ASCII byte at offset %d", i)
		}
	}

	for _, line := range strings.Split(string(raw), "\r\n") {
		if len(line) > 998 {
			t.Fatalf("line exceeds 998 chars: %d", len(line))
		}
	}

	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("failed to parse message: %v", err)
	}

	if d, err := msg.Header.Date(); err != nil || !d.Equal(time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected Date header: %v %v", d, err)
	}

	if id := msg.Header.Get("Message-ID"); !strings.HasPrefix(id, "<") || !strings.HasSuffix(id, "@example.com>") {
		t.Fatalf("unexpected Message-ID: %q", id)
	}

	subject, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	if err != nil || subject != "Bestätige deine E-Mail" {
		t.Fatalf("unexpected subject: %q %v", subject, err)
	}

	_, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil {
		t.Fatalf("bad content type: %v", err)
	}

	mr := multipart.NewReader(msg.Body, params["boundary"])
	var bodies []string
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("bad part: %v", err)
		}
		b, _ := io.ReadAll(part)
		bodies = append(bodies, strings.ReplaceAll(string(b), "\r\n", "\n"))
	}

	if len(bodies) != 2 || bodies[0] != "Hallo\nWelt" || bodies[1] != "<p>"+longLine+"</p>\n<p>zwei</p>" {
		t.Fatalf("unexpected bodies: %q", bodies)
	}
}
