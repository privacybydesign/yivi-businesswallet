package mailer

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/safehttp"
)

// fakeSMTP is a minimal SMTP server: enough of the protocol for one message, and
// no STARTTLS, which is what a plaintext relay (MailHog in dev) looks like.
type fakeSMTP struct {
	listener net.Listener
	mu       sync.Mutex
	commands []string
	data     string
}

func newFakeSMTP(t *testing.T) *fakeSMTP {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	server := &fakeSMTP{listener: listener}
	go server.serve()
	t.Cleanup(func() { _ = listener.Close() })
	return server
}

func (s *fakeSMTP) hostPort(t *testing.T) (string, int) {
	t.Helper()
	host, port, err := net.SplitHostPort(s.listener.Addr().String())
	if err != nil {
		t.Fatalf("split addr: %v", err)
	}
	number, err := strconv.Atoi(port)
	if err != nil {
		t.Fatalf("port: %v", err)
	}
	return host, number
}

func (s *fakeSMTP) serve() {
	conn, err := s.listener.Accept()
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()

	reader := bufio.NewReader(conn)
	write := func(line string) { _, _ = fmt.Fprintf(conn, "%s\r\n", line) }
	write("220 fake ESMTP")

	inData := false
	var body strings.Builder
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")

		if inData {
			if line == "." {
				inData = false
				s.mu.Lock()
				s.data = body.String()
				s.mu.Unlock()
				write("250 2.0.0 Ok")
				continue
			}
			body.WriteString(line + "\n")
			continue
		}

		s.mu.Lock()
		s.commands = append(s.commands, line)
		s.mu.Unlock()

		switch {
		case strings.HasPrefix(line, "EHLO"):
			// No STARTTLS and no AUTH: a plaintext relay.
			write("250-fake")
			write("250 8BITMIME")
		case strings.HasPrefix(line, "MAIL FROM"), strings.HasPrefix(line, "RCPT TO"):
			write("250 2.0.0 Ok")
		case line == "DATA":
			inData = true
			write("354 End data with <CR><LF>.<CR><LF>")
		case line == "QUIT":
			write("221 2.0.0 Bye")
			return
		default:
			write("502 5.5.1 Command not implemented")
		}
	}
}

func (s *fakeSMTP) sawCommand(prefix string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, command := range s.commands {
		if strings.HasPrefix(command, prefix) {
			return true
		}
	}
	return false
}

func (s *fakeSMTP) message() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data
}

// The MailHog-style path is unchanged by the mechanism switch: an empty username
// still sends without authenticating at all.
func TestSendDeliversWithoutAuthentication(t *testing.T) {
	server := newFakeSMTP(t)
	host, port := server.hostPort(t)

	err := New(true).Send(Config{
		Host: host, Port: port,
		FromName: "Acme BV", FromAddress: "no-reply@acme.example",
	}, Message{
		To: "person@example.org", Subject: "Hello",
		TextBody: "plain body", HTMLBody: "<p>html body</p>",
	})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if server.sawCommand("AUTH") {
		t.Error("an unauthenticated send issued an AUTH command")
	}
	if !strings.Contains(server.message(), base64.StdEncoding.EncodeToString([]byte("plain body"))) {
		t.Errorf("the relay did not receive the body:\n%s", server.message())
	}
}

// A relay that does not offer STARTTLS must not receive a bearer token: the send
// fails before AUTH, and nothing is handed over.
func TestSendRefusesXOAuth2WithoutStartTLS(t *testing.T) {
	server := newFakeSMTP(t)
	host, port := server.hostPort(t)

	err := New(true).Send(Config{
		Host: host, Port: port, AuthMechanism: AuthXOAuth2,
		FromAddress: "no-reply@acme.example", AccessToken: "access-token-1",
	}, Message{To: "person@example.org", Subject: "Hello", TextBody: "plain body"})
	if err == nil {
		t.Fatal("the token was offered to a relay with no STARTTLS")
	}
	if !strings.Contains(err.Error(), "STARTTLS") {
		t.Errorf("err = %v, want it to name the missing STARTTLS", err)
	}
	if server.sawCommand("AUTH") {
		t.Error("an AUTH command was issued over an unencrypted connection")
	}
	if server.message() != "" {
		t.Error("a message was delivered despite the refusal")
	}
}

// An unusable config is refused before the transport dials, so a misconfigured
// org does not open a connection on every send to learn the same thing.
func TestSendRefusesAnUnusableConfigBeforeDialing(t *testing.T) {
	server := newFakeSMTP(t)
	host, port := server.hostPort(t)

	err := New(true).Send(Config{
		Host: host, Port: port, AuthMechanism: AuthXOAuth2,
		FromAddress: "no-reply@acme.example",
	}, Message{To: "person@example.org", Subject: "Hello"})
	if err == nil {
		t.Fatal("a config with no access token was sent with")
	}
	if server.sawCommand("EHLO") {
		t.Error("the transport dialed before validating the config")
	}
}

// A server that accepts the connection and then says nothing must not hold the
// caller: the send gives up at its deadline.
func TestSendGivesUpOnASilentServer(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	accepted := make(chan net.Conn, 1)
	go func() {
		if conn, err := listener.Accept(); err == nil {
			accepted <- conn
		}
	}()
	t.Cleanup(func() {
		select {
		case conn := <-accepted:
			_ = conn.Close()
		default:
		}
	})
	host, portText, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatalf("split address: %v", err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatalf("port: %v", err)
	}

	const timeout = 200 * time.Millisecond
	started := time.Now()
	err = SMTPSender{Timeout: timeout, AllowPrivateHosts: true}.Send(Config{
		Host: host, Port: port,
		FromName: "Acme BV", FromAddress: "no-reply@acme.example",
	}, Message{To: "person@example.org", Subject: "Hello", TextBody: "plain body"})
	if err == nil {
		t.Fatal("Send to a silent server succeeded")
	}
	if waited := time.Since(started); waited > 20*timeout {
		t.Fatalf("Send took %s, want it to stop near its %s deadline", waited, timeout)
	}
}

// The recipient comes from user input: anything but exactly one address (a list,
// a display name) is refused before dialing, so it never reaches the To header.
func TestSendRefusesARecipientThatIsNotOneAddress(t *testing.T) {
	server := newFakeSMTP(t)
	host, port := server.hostPort(t)

	for _, to := range []string{"a@example.org, b@example.org", "Mallory <a@example.org>", "not-an-address", `"victim@evil.example>, <x"@example.org`} {
		err := New(true).Send(Config{Host: host, Port: port, FromAddress: "no-reply@acme.example"},
			Message{To: to, Subject: "Hello"})
		if err == nil {
			t.Errorf("Send(To: %q) = nil, want an error", to)
		}
	}
	if server.sawCommand("EHLO") {
		t.Error("the transport dialed before validating the recipient")
	}
}

// An organization's admin picks the mail server, so it may not name a machine
// on our own network. The deployment's own server may be one.
func TestSendReachesPrivateHostsOnlyWhenTrusted(t *testing.T) {
	server := newFakeSMTP(t)
	host, port := server.hostPort(t)
	cfg := Config{Host: host, Port: port, FromAddress: "no-reply@acme.example"}
	msg := Message{To: "person@example.org", Subject: "Hello", TextBody: "plain body"}

	if err := New(false).Send(cfg, msg); !errors.Is(err, safehttp.ErrPrivateNetwork) {
		t.Errorf("Send to loopback = %v, want ErrPrivateNetwork", err)
	}
	if server.sawCommand("EHLO") {
		t.Error("the transport connected to a private host")
	}
	cfg.Trusted = true
	if err := New(false).Send(cfg, msg); err != nil {
		t.Errorf("Send to the deployment's own server: %v", err)
	}
}

// On port 465 the server speaks TLS from the first byte.
func TestSendUsesImplicitTLSOnPort465(t *testing.T) {
	certSource := httptest.NewUnstartedServer(nil)
	certSource.StartTLS()
	defer certSource.Close()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	server := &fakeSMTP{listener: tls.NewListener(listener, &tls.Config{Certificates: certSource.TLS.Certificates})}
	go server.serve()

	roots := x509.NewCertPool()
	roots.AddCert(certSource.Certificate())
	var dialed string
	sender := SMTPSender{rootCAs: roots, dial: func(ctx context.Context, network, addr string) (net.Conn, error) {
		dialed = addr
		return (&net.Dialer{}).DialContext(ctx, network, listener.Addr().String())
	}}
	err = sender.Send(Config{Host: "example.com", Port: 465, FromAddress: "no-reply@acme.example"},
		Message{To: "person@example.org", Subject: "Hello", TextBody: "plain body"})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if dialed != "example.com:465" {
		t.Errorf("dialed %q", dialed)
	}
	if server.message() == "" {
		t.Error("the server received no message")
	}
}
