// Package regulascan takes a flow's document photo through a self-hosted
// Regula Document Reader web service (the regulaforensics/docreader image):
// the person photographs the document on the wallet's own scan page, the page
// uploads the photos here, and DocReader reads and judges them. DocReader
// keeps nothing of a processed image, so the scan's transaction and its
// result live in the wallet (Store), sealed, until the proofing request has
// taken them. Scanner is the proofing service's document scanner, next to
// CM.com's ID Scan (internal/idscan), whose result types it answers in.
package regulascan

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// DefaultScenario is the DocReader processing scenario a scan runs: the full
// read (MRZ, printed text, document type) with the authenticity checks a
// photo in visible light allows. A licence without authenticity runs
// ScenarioFullProcess, which leaves every document's verdict open.
const DefaultScenario = "FullAuth"

// ScenarioFullProcess is the full read without the authenticity checks.
const ScenarioFullProcess = "FullProcess"

// lightWhite is DocReader's light index of a photo taken in visible light.
const lightWhite = 6

// maxResponseBytes caps a DocReader answer: it holds the cropped pages and
// every crop of a field, a few megabytes for two sharp photos.
const maxResponseBytes = 64 << 20

// HTTP header names and values the client sets.
const (
	headerContentType = "Content-Type"
	contentTypeJSON   = "application/json"
)

// Client talks to one DocReader instance.
type Client struct {
	baseURL  string
	scenario string
	http     *http.Client
}

// NewClient returns a client of the DocReader at baseURL (e.g.
// http://docreader:8080) that reads with scenario, DefaultScenario when
// empty.
func NewClient(baseURL, scenario string, httpClient *http.Client) *Client {
	if scenario == "" {
		scenario = DefaultScenario
	}
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), scenario: scenario, http: httpClient}
}

type processRequest struct {
	ProcessParam processParam   `json:"processParam"`
	List         []processImage `json:"List"`
}

type processParam struct {
	Scenario   string     `json:"scenario"`
	AuthParams authParams `json:"authParams"`
}

// authParams switches off the checks that tell a live document from a
// screen or a printout: they need DocReader's own capture component, with a
// licence in the browser, and without it leave the verdict open.
type authParams struct {
	CheckLiveness bool `json:"checkLiveness"`
}

type processImage struct {
	ImageData imageData `json:"ImageData"`
	Light     int       `json:"light"`
	PageIndex int       `json:"page_idx"`
}

type imageData struct {
	Image string `json:"image"`
}

// Ping reports whether DocReader answers.
func (c *Client) Ping(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/ping", nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("regulascan: ping: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("regulascan: ping: status %d", resp.StatusCode)
	}
	return nil
}

// process has DocReader read pages, the photos of one document in order:
// its front, then its back.
func (c *Client) process(ctx context.Context, pages [][]byte) (reading, error) {
	body := processRequest{ProcessParam: processParam{Scenario: c.scenario}}
	for i, page := range pages {
		body.List = append(body.List, processImage{
			ImageData: imageData{Image: base64.StdEncoding.EncodeToString(page)}, Light: lightWhite, PageIndex: i,
		})
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return reading{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/process", bytes.NewReader(raw))
	if err != nil {
		return reading{}, err
	}
	req.Header.Set(headerContentType, contentTypeJSON)
	resp, err := c.http.Do(req)
	if err != nil {
		return reading{}, fmt.Errorf("regulascan: process: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return reading{}, fmt.Errorf("regulascan: process: status %d", resp.StatusCode)
	}
	var out processResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(&out); err != nil {
		return reading{}, fmt.Errorf("regulascan: process: decode: %w", err)
	}
	return out.reading(), nil
}
