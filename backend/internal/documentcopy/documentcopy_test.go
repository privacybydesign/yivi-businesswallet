package documentcopy

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"

	"github.com/digitorus/pdf"
)

// encodedImage is a w×h image of one colour, encoded by encode.
func encodedImage(t *testing.T, w, h int, encode func(*bytes.Buffer, image.Image) error) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := range w {
		for y := range h {
			img.Set(x, y, color.RGBA{R: 200, G: 30, B: 30, A: 255})
		}
	}
	var b bytes.Buffer
	if err := encode(&b, img); err != nil {
		t.Fatalf("encode: %v", err)
	}
	return b.Bytes()
}

func pngOf(b *bytes.Buffer, img image.Image) error  { return png.Encode(b, img) }
func jpegOf(b *bytes.Buffer, img image.Image) error { return jpeg.Encode(b, img, nil) }

// pageText is every piece of text on the PDF's one page, after checking it
// has exactly one. The reader leaves out the spaces between words, so
// containsText compares without them.
func pageText(t *testing.T, doc []byte) string {
	t.Helper()
	r, err := pdf.NewReader(bytes.NewReader(doc), int64(len(doc)))
	if err != nil {
		t.Fatalf("read PDF: %v", err)
	}
	if r.NumPage() != 1 {
		t.Fatalf("pages = %d, want 1", r.NumPage())
	}
	var b strings.Builder
	for _, text := range r.Page(1).Content().Text {
		b.WriteString(text.S)
	}
	return b.String()
}

// containsText reports whether text holds want, spaces left out of both.
func containsText(text, want string) bool {
	return strings.Contains(strings.ReplaceAll(text, " ", ""), strings.ReplaceAll(want, " ", ""))
}

// A copy is one page a reader opens, with the title, the lines and both
// sides of the document.
func TestRenderFrontAndBack(t *testing.T) {
	doc, err := Render(Page{
		Title:  "Kopie identiteitsbewijs",
		Lines:  []string{"Naam: Anna Jansen", "Geboortedatum: 1990-04-12"},
		Images: [][]byte{encodedImage(t, 300, 200, pngOf), encodedImage(t, 300, 200, jpegOf)},
	})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !bytes.HasPrefix(doc, []byte("%PDF-1.4")) {
		t.Errorf("document starts %q, want a PDF header", doc[:8])
	}
	text := pageText(t, doc)
	for _, want := range []string{"Kopie identiteitsbewijs", "Naam: Anna Jansen", "Geboortedatum: 1990-04-12"} {
		if !containsText(text, want) {
			t.Errorf("page text %q lacks %q", text, want)
		}
	}
	if n := bytes.Count(doc, []byte("/Subtype /Image")); n != 2 {
		t.Errorf("images = %d, want 2", n)
	}
}

// A name with letters beyond ASCII prints as written, and the delimiters of
// a PDF string do not end it early.
func TestRenderWinAnsiText(t *testing.T) {
	doc, err := Render(Page{
		Title:  "Kopie (voorkant) \\ achterkant",
		Lines:  []string{"Naam: Zoë Ångström-Müller"},
		Images: [][]byte{encodedImage(t, 10, 10, pngOf)},
	})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	text := pageText(t, doc)
	for _, want := range []string{"Kopie (voorkant) \\ achterkant", "Zoë Ångström-Müller"} {
		if !containsText(text, want) {
			t.Errorf("page text %q lacks %q", text, want)
		}
	}
}

// A letter WinAnsi lacks prints as a question mark instead of breaking the
// page.
func TestPDFStringReplacesWhatWinAnsiLacks(t *testing.T) {
	if got := pdfString("Ł"); got != "?" {
		t.Errorf("pdfString(Ł) = %q, want ?", got)
	}
}

// A grey photo is embedded as RGB, the colour space the page names.
func TestRenderGreyImage(t *testing.T) {
	grey := image.NewGray(image.Rect(0, 0, 20, 10))
	var b bytes.Buffer
	if err := png.Encode(&b, grey); err != nil {
		t.Fatalf("encode: %v", err)
	}
	doc, err := Render(Page{Title: "Kopie", Images: [][]byte{b.Bytes()}})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	start := bytes.Index(doc, []byte("/Filter /DCTDecode"))
	stream := doc[bytes.Index(doc[start:], []byte("stream\n"))+start+len("stream\n"):]
	embedded, err := jpeg.Decode(bytes.NewReader(stream))
	if err != nil {
		t.Fatalf("decode embedded JPEG: %v", err)
	}
	if _, isGrey := embedded.(*image.Gray); isGrey {
		t.Error("embedded JPEG is grey, the page says DeviceRGB")
	}
}

// No photo, too many photos or one that is not an image is no copy.
func TestRenderRefuses(t *testing.T) {
	img := encodedImage(t, 10, 10, pngOf)
	for name, tc := range map[string]struct {
		images [][]byte
		want   error
	}{
		"none":    {nil, ErrNoImage},
		"three":   {[][]byte{img, img, img}, ErrTooManyImages},
		"not one": {[][]byte{[]byte("not an image")}, image.ErrFormat},
	} {
		if _, err := Render(Page{Title: "Kopie", Images: tc.images}); !errors.Is(err, tc.want) {
			t.Errorf("%s: Render = %v, want %v", name, err, tc.want)
		}
	}
}
