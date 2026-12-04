package mailer

import (
	"encoding/base64"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
	"testing"
)

var testCfg = Config{
	Host:        "mail.example.org",
	Port:        25,
	FromName:    "Acme BV",
	FromAddress: "no-reply@example.org",
}

// A message with no inline images stays a bare multipart/alternative, so ordinary
// mail is unchanged by the related-wrapper support.
func TestBuildMIMEPlainMessageIsAlternativeOnly(t *testing.T) {
	mime := buildMIME(testCfg, Message{
		To:       "user@example.com",
		Subject:  "Hello",
		TextBody: "plain body",
		HTMLBody: "<p>html body</p>",
	})

	if !strings.Contains(mime, "Content-Type: multipart/alternative; boundary="+altBoundary) {
		t.Errorf("plain message is not multipart/alternative:\n%s", mime)
	}
	if strings.Contains(mime, "multipart/related") {
		t.Errorf("plain message should not carry a related wrapper:\n%s", mime)
	}
	if !strings.Contains(mime, base64.StdEncoding.EncodeToString([]byte("plain body"))) || !strings.Contains(mime, base64.StdEncoding.EncodeToString([]byte("<p>html body</p>"))) {
		t.Errorf("plain message is missing a part:\n%s", mime)
	}
}

// A message with an inline image wraps the alternative in a multipart/related and
// attaches the image as a base64 part keyed by its Content-ID.
func TestBuildMIMEInlineImageWrapsInRelated(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n-not-a-real-image-but-enough-bytes-to-wrap-past-seventy-six-base64-chars")
	mime := buildMIME(testCfg, Message{
		To:       "user@example.com",
		Subject:  "Hello",
		TextBody: "plain body",
		HTMLBody: `<img src="cid:orglogo" />`,
		Inline: []InlineImage{{
			ContentID:   "orglogo",
			ContentType: "image/png",
			Bytes:       png,
		}},
	})

	if !strings.Contains(mime, "Content-Type: multipart/related; boundary="+relBoundary) {
		t.Errorf("inline message is not wrapped in multipart/related:\n%s", mime)
	}
	// The alternative still carries both body parts, nested inside the related.
	if !strings.Contains(mime, "Content-Type: multipart/alternative; boundary="+altBoundary) {
		t.Errorf("inline message lost its alternative:\n%s", mime)
	}
	for _, want := range []string{
		"Content-Type: image/png",
		"Content-Transfer-Encoding: base64",
		"Content-ID: <orglogo>",
		"Content-Disposition: inline",
	} {
		if !strings.Contains(mime, want) {
			t.Errorf("inline part is missing %q:\n%s", want, mime)
		}
	}
	// The image bytes round-trip through base64.
	if !strings.Contains(mime, base64.StdEncoding.EncodeToString(png)[:20]) {
		t.Errorf("inline part does not carry the encoded image:\n%s", mime)
	}
	if !strings.HasSuffix(strings.TrimRight(mime, "\r\n"), "--"+relBoundary+"--") {
		t.Errorf("inline message does not close the related wrapper:\n%s", mime)
	}
}

// A long payload is folded to 76-character lines, the RFC 2045 limit.
func TestWrapBase64FoldsLines(t *testing.T) {
	wrapped := wrapBase64(make([]byte, 300))
	for line := range strings.SplitSeq(wrapped, "\r\n") {
		if len(line) > 76 {
			t.Errorf("base64 line exceeds 76 chars (%d): %q", len(line), line)
		}
	}
}

// A body line that repeats a boundary must not end the text part and add a part
// of its own: the bodies are base64, so they come back out exactly as sent.
func TestBuildMIMEBodyCannotInjectParts(t *testing.T) {
	injected := "hi\r\n--" + altBoundary + "\r\nContent-Type: text/html\r\n\r\n<a href=\"https://evil.example\">pay</a>\r\n"
	raw := buildMIME(testCfg, Message{To: "user@example.com", Subject: "Hi", TextBody: injected, HTMLBody: "<p>ok</p>"})

	msg, err := mail.ReadMessage(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	_, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil {
		t.Fatal(err)
	}
	r := multipart.NewReader(msg.Body, params["boundary"])
	var bodies []string
	for {
		p, err := r.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(base64.NewDecoder(base64.StdEncoding, p))
		bodies = append(bodies, strings.TrimRight(string(b), "\r\n"))
	}
	if len(bodies) != 2 || bodies[0] != strings.TrimRight(injected, "\r\n") || bodies[1] != "<p>ok</p>" {
		t.Fatalf("got %d parts %q, want the text and HTML body unchanged", len(bodies), bodies)
	}
}

// A sender name with quotes or a comma, and non-ASCII in the name or subject,
// must come back out of a standard parser exactly as given.
func TestBuildMIMEEncodesHeaders(t *testing.T) {
	cfg := testCfg
	cfg.FromName = `Acme, "BV" één`
	subject := "Factuur – één"
	raw := buildMIME(cfg, Message{To: "user@example.com", Subject: subject, TextBody: "t", HTMLBody: "h"})

	msg, err := mail.ReadMessage(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	from, err := msg.Header.AddressList("From")
	if err != nil || len(from) != 1 || from[0].Name != cfg.FromName || from[0].Address != cfg.FromAddress {
		t.Errorf("From = %v (err %v), want %q <%s>", from, err, cfg.FromName, cfg.FromAddress)
	}
	if got, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject")); err != nil || got != subject {
		t.Errorf("Subject decodes to %q (err %v), want %q", got, err, subject)
	}
	head, _, _ := strings.Cut(raw, "\r\n\r\n")
	for _, r := range head {
		if r > 127 {
			t.Fatalf("headers carry raw non-ASCII %q:\n%s", r, head)
		}
	}
}
