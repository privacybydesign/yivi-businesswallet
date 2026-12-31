// Package mailer is the SMTP transport seam: it sends a message given an explicit
// SMTP configuration (resolved per-org by the caller). It is the mail analogue of
// the other provider seams — no domain logic, just the wire protocol. Auth is
// omitted when the mechanism is AuthPlain and Username is empty (e.g. MailHog in
// dev).
//
// Acquiring the bearer token an AuthXOAuth2 send authenticates with is not the
// wire protocol and is not done here: the caller resolves it (internal/mailoauth)
// and hands it over as Config.AccessToken. net/smtp takes no context, so a token
// fetch inside Send could not be bounded by the caller's deadline anyway.
package mailer

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/safehttp"
)

const (
	dialTimeout = 15 * time.Second
	// sendTimeout bounds everything after the dial. It leaves room for a signed
	// PDF going to a slow relay, and stays under signing.DeliverTimeout.
	sendTimeout = 100 * time.Second
	// implicitTLSPort is where a server speaks TLS from the first byte (RFC 8314).
	implicitTLSPort = 465
)

// AuthMechanism selects how a send authenticates to the SMTP server.
type AuthMechanism string

const (
	// AuthPlain is SMTP AUTH PLAIN with a username and password. It is the
	// default, and it is what an ordinary relay speaks.
	AuthPlain AuthMechanism = "plain"
	// AuthXOAuth2 is SASL XOAUTH2 with an OAuth2 bearer token. Microsoft 365
	// (Exchange Online) requires it: Basic Authentication for SMTP AUTH is off on
	// most tenants, so a password there is no longer a usable credential.
	AuthXOAuth2 AuthMechanism = "xoauth2"
)

// KnownMechanism reports whether m is a mechanism this transport can speak. The
// empty string is not one: callers normalise it to AuthPlain first.
func KnownMechanism(m AuthMechanism) bool {
	return m == AuthPlain || m == AuthXOAuth2
}

// Config is the SMTP connection + identity a single send uses.
type Config struct {
	Host string
	Port int
	// AuthMechanism is how the send authenticates; the empty string means
	// AuthPlain, so a config written before XOAUTH2 existed keeps working.
	AuthMechanism AuthMechanism
	Username      string
	Password      string
	// AccessToken is the OAuth2 bearer token an AuthXOAuth2 send authenticates
	// with. It is resolved per send by the caller (tokens are short-lived), never
	// stored on the settings row.
	AccessToken string
	// FromName is the display name; FromAddress the envelope/from address.
	FromName    string
	FromAddress string
	// Trusted marks the deployment's own server, which may be on a private
	// address. A server an organization chose never is.
	Trusted bool
}

// authIdentity is the mailbox an XOAUTH2 exchange names. Microsoft 365 wants the
// mailbox being sent as, which is the from address for an app-only registration;
// Username stays the override for a tenant whose submitting mailbox differs.
func (c Config) authIdentity() string {
	if c.Username != "" {
		return c.Username
	}
	return c.FromAddress
}

// Message is a single outbound e-mail (HTML + plain-text alternative), with any
// inline images the HTML references by cid:, plus any file attachments.
type Message struct {
	To       string
	Subject  string
	HTMLBody string
	TextBody string
	// Inline holds images embedded as related parts, each referenced from HTMLBody
	// by cid:<ContentID> (e.g. an org's logo). Empty for a plain message, in which
	// case the wire form stays a bare multipart/alternative.
	Inline []InlineImage
	// Attachments holds files delivered alongside the message as downloadable parts
	// (Content-Disposition: attachment). When present, the whole body is wrapped in a
	// multipart/mixed so a client shows the message and the files separately.
	Attachments []Attachment
}

// Attachment is a file delivered with the message as a downloadable part. The
// bytes are sent as-is; the transport base64-encodes them.
type Attachment struct {
	Filename    string
	ContentType string
	Bytes       []byte
}

// InlineImage is an image carried inside the message as a related MIME part and
// referenced from the HTML by cid:<ContentID>, so it renders in clients that block
// remote images (Gmail, Outlook) and offline. The bytes are sent as-is; the
// transport base64-encodes them.
type InlineImage struct {
	ContentID   string
	ContentType string
	Bytes       []byte
}

// validate rejects a config the transport cannot act on, before it opens a
// connection. An XOAUTH2 send with no token would otherwise dial, greet and only
// then fail — and it fails identically for a stale token, which is exactly the
// distinction an admin reading the error needs.
func (c Config) validate() error {
	if c.AuthMechanism != "" && !KnownMechanism(c.AuthMechanism) {
		return fmt.Errorf("mailer: unknown auth mechanism %q", c.AuthMechanism)
	}
	if c.AuthMechanism == AuthXOAuth2 {
		if c.AccessToken == "" {
			return fmt.Errorf("mailer: %s needs an access token", AuthXOAuth2)
		}
		if c.authIdentity() == "" {
			return fmt.Errorf("mailer: %s needs a username or a from address to authenticate as", AuthXOAuth2)
		}
	}
	return nil
}

// auth picks the smtp.Auth for this config, or nil when the send is unauthenticated
// (an open relay). secured reports whether the connection is already encrypted.
func (c Config) auth(secured bool) (smtp.Auth, error) {
	if c.AuthMechanism == AuthXOAuth2 {
		// Refused here as well as in Start: a server that does not offer STARTTLS
		// should not get as far as an AUTH command carrying a bearer token, and the
		// reason an admin reads should name the server's missing TLS rather than
		// the auth exchange.
		if !secured {
			return nil, fmt.Errorf("mailer: %s requires STARTTLS but %s did not offer it", AuthXOAuth2, c.Host)
		}
		return XOAuth2Auth(c.authIdentity(), c.AccessToken), nil
	}
	if c.Username == "" {
		return nil, nil
	}
	return smtp.PlainAuth("", c.Username, c.Password, c.Host), nil
}

// Sender sends a message over SMTP using the given config.
type Sender interface {
	Send(cfg Config, msg Message) error
}

// SMTPSender is the real net/smtp-backed sender.
type SMTPSender struct {
	// Timeout bounds one send after the dial; zero is sendTimeout.
	Timeout time.Duration
	// AllowPrivateHosts lifts the public-address rule for every server; for a
	// local stack.
	AllowPrivateHosts bool

	// dial and rootCAs replace the network and the trusted roots in tests.
	dial    func(ctx context.Context, network, addr string) (net.Conn, error)
	rootCAs *x509.CertPool
}

func New(allowPrivateHosts bool) SMTPSender { return SMTPSender{AllowPrivateHosts: allowPrivateHosts} }

func (s SMTPSender) connect(cfg Config, addr string) (net.Conn, error) {
	dial := s.dial
	if dial == nil {
		dial = safehttp.Policy{AllowInsecureHTTP: s.AllowPrivateHosts || cfg.Trusted}.DialContext
	}
	ctx, cancel := context.WithTimeout(context.Background(), dialTimeout)
	defer cancel()
	return dial(ctx, "tcp", addr)
}

func (s SMTPSender) timeout() time.Duration {
	if s.Timeout > 0 {
		return s.Timeout
	}
	return sendTimeout
}

// Send delivers the message. It uses TLS from the start on port 465, elsewhere
// STARTTLS when the server offers it, and
// authenticates with PLAIN when a username is set; a MailHog-style open relay
// (no auth, no TLS) works with an empty username. With AuthXOAuth2 it
// authenticates with the config's bearer token instead, and then STARTTLS is
// required rather than opportunistic.
func (s SMTPSender) Send(cfg Config, msg Message) error {
	if err := cfg.validate(); err != nil {
		return err
	}
	// The recipient is user input; only a single bare address may reach the To header.
	to, err := mail.ParseAddress(msg.To)
	if err != nil || to.Name != "" || (&mail.Address{Address: to.Address}).String() != "<"+to.Address+">" {
		return fmt.Errorf("mailer: recipient %q is not one email address", msg.To)
	}
	msg.To = to.Address
	addr := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))

	conn, err := s.connect(cfg, addr)
	if err != nil {
		return fmt.Errorf("mailer: dial %s: %w", addr, err)
	}

	// One deadline for the whole exchange: without it a server that accepts the
	// connection and then goes quiet holds the caller for ever. It survives
	// STARTTLS, which wraps this same connection.
	if err := conn.SetDeadline(time.Now().Add(s.timeout())); err != nil {
		_ = conn.Close()
		return fmt.Errorf("mailer: set deadline: %w", err)
	}

	tlsConfig := &tls.Config{ServerName: cfg.Host, MinVersion: tls.VersionTLS12, RootCAs: s.rootCAs}
	secured := cfg.Port == implicitTLSPort
	if secured {
		conn = tls.Client(conn, tlsConfig)
	}

	client, err := smtp.NewClient(conn, cfg.Host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("mailer: smtp client: %w", err)
	}
	defer func() { _ = client.Close() }()

	if ok, _ := client.Extension("STARTTLS"); ok && !secured {
		if err := client.StartTLS(tlsConfig); err != nil {
			return fmt.Errorf("mailer: starttls: %w", err)
		}
		secured = true
	}

	if auth, err := cfg.auth(secured); err != nil {
		return err
	} else if auth != nil {
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("mailer: auth: %w", err)
		}
	}

	if err := client.Mail(cfg.FromAddress); err != nil {
		return fmt.Errorf("mailer: mail from: %w", err)
	}
	if err := client.Rcpt(msg.To); err != nil {
		return fmt.Errorf("mailer: rcpt to: %w", err)
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("mailer: data: %w", err)
	}
	if _, err := w.Write([]byte(buildMIME(cfg, msg))); err != nil {
		return fmt.Errorf("mailer: write body: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("mailer: close body: %w", err)
	}
	return client.Quit()
}

// headerReplacer strips CR and LF from header values so a newline embedded in an
// org-admin-controlled input (from name/address, recipient, subject) cannot
// inject extra headers or split the message. The SMTP envelope (Mail/Rcpt) is
// already CR/LF-validated by net/smtp; the hand-built MIME headers below are not.
var headerReplacer = strings.NewReplacer("\r", "", "\n", "")

// Distinct boundaries for the three nesting levels: the alternative (text + HTML),
// the related wrapper (when the message has inline images) around it, and the mixed
// wrapper (when the message has attachments) around that.
const (
	altBoundary   = "ybw-alt-9f1c2a"
	relBoundary   = "ybw-rel-7d2b4e"
	mixedBoundary = "ybw-mix-3a8f61"
)

// buildMIME renders the message on the wire. With no inline images or attachments
// it is a bare multipart/alternative (text + HTML), unchanged from before; inline
// images wrap it in a multipart/related so cid: references resolve; attachments
// wrap the whole body in a multipart/mixed with each file as a disposition:attachment
// part.
func buildMIME(cfg Config, msg Message) string {
	// mail.Address and QEncoding quote and RFC 2047-encode names and subjects with
	// commas, quotes or non-ASCII, which the wire format cannot carry raw.
	from := (&mail.Address{Name: cfg.FromName, Address: cfg.FromAddress}).String()
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\n", headerReplacer.Replace(from))
	fmt.Fprintf(&b, "To: %s\r\n", headerReplacer.Replace(msg.To))
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", headerReplacer.Replace(msg.Subject)))
	b.WriteString("MIME-Version: 1.0\r\n")

	if len(msg.Attachments) == 0 {
		writeBody(&b, msg)
		return b.String()
	}

	fmt.Fprintf(&b, "Content-Type: multipart/mixed; boundary=%s\r\n\r\n", mixedBoundary)
	fmt.Fprintf(&b, "--%s\r\n", mixedBoundary)
	writeBody(&b, msg)
	for _, att := range msg.Attachments {
		writeAttachment(&b, att)
	}
	fmt.Fprintf(&b, "--%s--\r\n", mixedBoundary)
	return b.String()
}

// writeBody writes the message body entity (its own Content-Type header first, so
// it works both at the top level and as a part of the mixed wrapper): a bare
// multipart/alternative with no inline images, or a multipart/related wrapping the
// alternative when there are.
func writeBody(b *strings.Builder, msg Message) {
	if len(msg.Inline) == 0 {
		writeAlternative(b, msg)
		return
	}
	fmt.Fprintf(b, "Content-Type: multipart/related; boundary=%s\r\n\r\n", relBoundary)
	fmt.Fprintf(b, "--%s\r\n", relBoundary)
	writeAlternative(b, msg)
	for _, img := range msg.Inline {
		writeInlineImage(b, img)
	}
	fmt.Fprintf(b, "--%s--\r\n", relBoundary)
}

// writeAttachment writes one base64 file part of the mixed wrapper, shown by the
// client as a downloadable attachment.
func writeAttachment(b *strings.Builder, att Attachment) {
	contentType := att.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	fmt.Fprintf(b, "--%s\r\n", mixedBoundary)
	fmt.Fprintf(b, "Content-Type: %s\r\n", headerReplacer.Replace(contentType))
	b.WriteString("Content-Transfer-Encoding: base64\r\n")
	// mime.FormatMediaType emits the RFC 2231 filename*= form for a non-ASCII name
	// (the normal case for a Dutch user base) and correctly escapes it — %q is Go
	// quoting, not a MIME quoted-string, and would put raw 8-bit bytes in a header.
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": att.Filename})
	if disposition == "" {
		// FormatMediaType returns "" only for an unrepresentable value; fall back to a
		// bare attachment disposition rather than emitting a malformed header.
		disposition = "attachment"
	}
	fmt.Fprintf(b, "Content-Disposition: %s\r\n\r\n", disposition)
	b.WriteString(wrapBase64(att.Bytes))
	b.WriteString("\r\n")
}

// writeAlternative writes the multipart/alternative entity: its own Content-Type
// header, the text/plain part, then the text/html part. Written both at the top
// level (a plain message) and as the first part of the related wrapper, so the two
// paths cannot render the body differently.
func writeAlternative(b *strings.Builder, msg Message) {
	fmt.Fprintf(b, "Content-Type: multipart/alternative; boundary=%s\r\n\r\n", altBoundary)

	// Base64, so a body line that repeats a boundary cannot start a part of its own.
	fmt.Fprintf(b, "--%s\r\n", altBoundary)
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: base64\r\n\r\n")
	fmt.Fprintf(b, "%s\r\n\r\n", wrapBase64([]byte(msg.TextBody)))

	fmt.Fprintf(b, "--%s\r\n", altBoundary)
	b.WriteString("Content-Type: text/html; charset=UTF-8\r\nContent-Transfer-Encoding: base64\r\n\r\n")
	fmt.Fprintf(b, "%s\r\n\r\n", wrapBase64([]byte(msg.HTMLBody)))

	fmt.Fprintf(b, "--%s--\r\n", altBoundary)
}

// writeInlineImage writes one base64 image part of the related wrapper, keyed by a
// Content-ID the HTML references as cid:<ContentID>. The angle brackets are the
// RFC 2045 form; the cid: URL in the HTML omits them.
func writeInlineImage(b *strings.Builder, img InlineImage) {
	contentType := img.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	fmt.Fprintf(b, "--%s\r\n", relBoundary)
	fmt.Fprintf(b, "Content-Type: %s\r\n", headerReplacer.Replace(contentType))
	b.WriteString("Content-Transfer-Encoding: base64\r\n")
	fmt.Fprintf(b, "Content-ID: <%s>\r\n", headerReplacer.Replace(img.ContentID))
	b.WriteString("Content-Disposition: inline\r\n\r\n")
	b.WriteString(wrapBase64(img.Bytes))
	b.WriteString("\r\n")
}

// wrapBase64 encodes the bytes and folds them to 76-character lines, the RFC 2045
// limit some SMTP servers enforce on a single line.
func wrapBase64(data []byte) string {
	const lineLength = 76
	encoded := base64.StdEncoding.EncodeToString(data)
	var b strings.Builder
	for len(encoded) > lineLength {
		b.WriteString(encoded[:lineLength])
		b.WriteString("\r\n")
		encoded = encoded[lineLength:]
	}
	b.WriteString(encoded)
	return b.String()
}
