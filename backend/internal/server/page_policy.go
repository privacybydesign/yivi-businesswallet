package server

import (
	"crypto/sha256"
	"encoding/base64"
	"log/slog"
	"os"
	"regexp"
	"strings"
)

const (
	headerCSP            = "Content-Security-Policy"
	headerReferrerPolicy = "Referrer-Policy"
	noReferrer           = "no-referrer"
	// 'self' and not 'none': the branding settings frame pages of the wallet.
	defaultFramePolicy = "frame-ancestors 'self'"
)

var inlineScript = regexp.MustCompile(`(?s)<script>(.*?)</script>`)

// contentPolicy is the CSP for what the index document at indexFile may load.
// Inline scripts are allowed by hash, read from the file since a build adds its
// own; inline styles as a whole, for the org theme and the mail previews.
// Images and frames may be any https one: credential logos and document scans
// come from addresses only known at run time.
func contentPolicy(indexFile string) string {
	scripts := []string{"script-src", "'self'"}
	index, err := os.ReadFile(indexFile) //nolint:gosec // the configured static directory's index, not request input
	if err != nil {
		slog.Error("spa index unreadable, its inline scripts will be blocked", slog.String("error", err.Error()))
	}
	for _, script := range inlineScript.FindAllSubmatch(index, -1) {
		sum := sha256.Sum256(script[1])
		scripts = append(scripts, "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'")
	}
	return strings.Join([]string{
		"default-src 'self'",
		strings.Join(scripts, " "),
		"style-src 'self' 'unsafe-inline'",
		"img-src 'self' data: blob: https:",
		"frame-src 'self' https:",
		"object-src 'none'",
		"base-uri 'none'",
		"form-action 'self'",
	}, "; ")
}
