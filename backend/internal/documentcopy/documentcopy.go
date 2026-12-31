// Package documentcopy makes a copy of an identity document as a one-page A4
// PDF: a title and a few lines naming whose document it is, then the photos of
// its sides, front first. A client that asks for a copy (Defensie wants a
// passport's front and back with nothing blacked out) gets the photos as they
// were taken: they are only re-encoded as JPEG, never cropped or covered.
//
// It writes the PDF itself, with the one standard font every reader has
// (Helvetica, WinAnsi) and the photos as DCT images, so it needs no PDF
// library and embeds no font.
package documentcopy

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"

	// PNG and WebP are what the engine hands besides JPEG; image.Decode
	// reads them once registered.
	_ "image/png"
	"strings"

	_ "golang.org/x/image/webp"
	"golang.org/x/text/encoding/charmap"
)

// Page is what goes on the copy.
type Page struct {
	// Title is the page's heading.
	Title string
	// Lines are printed under the title, one per line.
	Lines []string
	// Images are the document's photos, encoded as PNG, JPEG or WebP, in the
	// order they appear: front first.
	Images [][]byte
}

// ErrNoImage is a page with no photo of the document: no copy at all.
var ErrNoImage = errors.New("documentcopy: no image")

// maxImages is how many photos fit on the page: a document's two sides.
const maxImages = 2

// ErrTooManyImages is a page with more photos than one page holds.
var ErrTooManyImages = fmt.Errorf("documentcopy: more than %d images", maxImages)

// The page's geometry, in PDF points (1/72 inch): A4, with a margin on every
// side and a gap between the photos.
const (
	pageWidth   = 595.28
	pageHeight  = 841.89
	margin      = 56.0
	titleSize   = 18.0
	lineSize    = 11.0
	lineLeading = 16.0
	titleGap    = 10.0
	textGap     = 18.0
	imageGap    = 16.0
)

// jpegQuality is the quality a photo is re-encoded at: high enough that the
// copy reads as the photo did.
const jpegQuality = 92

// Render is page as a PDF.
func Render(page Page) ([]byte, error) {
	if len(page.Images) == 0 {
		return nil, ErrNoImage
	}
	if len(page.Images) > maxImages {
		return nil, ErrTooManyImages
	}
	photos := make([]photo, 0, len(page.Images))
	for i, encoded := range page.Images {
		p, err := newPhoto(encoded)
		if err != nil {
			return nil, fmt.Errorf("documentcopy: image %d: %w", i+1, err)
		}
		photos = append(photos, p)
	}

	var w writer
	w.header()
	// Objects 1-4 are fixed; the content stream is 5 and the photos follow.
	const (
		catalogObj = 1
		pagesObj   = 2
		pageObj    = 3
		fontObj    = 4
		contentObj = 5
		firstImage = 6
	)
	w.object(catalogObj, fmt.Sprintf("<< /Type /Catalog /Pages %d 0 R >>", pagesObj))
	w.object(pagesObj, fmt.Sprintf("<< /Type /Pages /Kids [%d 0 R] /Count 1 >>", pageObj))

	var xobjects strings.Builder
	for i := range photos {
		fmt.Fprintf(&xobjects, " /Im%d %d 0 R", i, firstImage+i)
	}
	w.object(pageObj, fmt.Sprintf(
		"<< /Type /Page /Parent %d 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /Font << /F1 %d 0 R >> /XObject <<%s >> >> /Contents %d 0 R >>",
		pagesObj, pageWidth, pageHeight, fontObj, xobjects.String(), contentObj))
	w.object(fontObj, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	w.stream(contentObj, "", content(page, photos))
	for i, p := range photos {
		w.stream(firstImage+i, fmt.Sprintf(
			"/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode",
			p.width, p.height), p.jpeg)
	}
	return w.finish(catalogObj), nil
}

// content is the page's content stream: the text from the top, then the
// photos stacked below it, each as large as its share of the rest allows.
func content(page Page, photos []photo) []byte {
	var b bytes.Buffer
	y := pageHeight - margin - titleSize
	fmt.Fprintf(&b, "BT /F1 %.0f Tf %.2f %.2f Td (%s) Tj ET\n", titleSize, margin, y, pdfString(page.Title))
	y -= titleGap
	for _, line := range page.Lines {
		y -= lineLeading
		fmt.Fprintf(&b, "BT /F1 %.0f Tf %.2f %.2f Td (%s) Tj ET\n", lineSize, margin, y, pdfString(line))
	}
	y -= textGap

	boxWidth := pageWidth - 2*margin
	boxHeight := (y - margin - imageGap*float64(len(photos)-1)) / float64(len(photos))
	for i, p := range photos {
		scale := min(boxWidth/float64(p.width), boxHeight/float64(p.height))
		width, height := float64(p.width)*scale, float64(p.height)*scale
		fmt.Fprintf(&b, "q %.2f 0 0 %.2f %.2f %.2f cm /Im%d Do Q\n", width, height, margin, y-height, i)
		y -= boxHeight + imageGap
	}
	return b.Bytes()
}

// photo is one of the document's photos, ready to embed.
type photo struct {
	width, height int
	jpeg          []byte
}

// newPhoto decodes encoded and re-encodes it as an RGB JPEG, the one image
// form a PDF reader shows without a decoder of its own.
func newPhoto(encoded []byte) (photo, error) {
	img, _, err := image.Decode(bytes.NewReader(encoded))
	if err != nil {
		return photo{}, err
	}
	// jpeg.Encode writes a grey image with one component, which DeviceRGB
	// would misread.
	if _, grey := img.(*image.Gray); grey {
		rgb := image.NewRGBA(img.Bounds())
		draw.Draw(rgb, rgb.Bounds(), img, img.Bounds().Min, draw.Src)
		img = rgb
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return photo{}, err
	}
	bounds := img.Bounds()
	return photo{width: bounds.Dx(), height: bounds.Dy(), jpeg: out.Bytes()}, nil
}

// pdfString is s as the body of a PDF literal string in WinAnsi, the
// standard font's encoding: a letter it lacks becomes "?", and the
// delimiters are escaped.
func pdfString(s string) string {
	var b strings.Builder
	for _, r := range s {
		c, ok := charmap.Windows1252.EncodeRune(r)
		if !ok {
			c = '?'
		}
		switch c {
		case '(', ')', '\\':
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	return b.String()
}

// writer writes a PDF's objects and keeps their offsets for the
// cross-reference table.
type writer struct {
	buf     bytes.Buffer
	offsets []int
}

func (w *writer) header() {
	// The comment's high bytes mark the file as binary to a transfer that
	// guesses.
	w.buf.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")
}

// begin starts object num. Objects are written in their numbers' order, as
// Render does, so an object's offset is the cross-reference entry num.
func (w *writer) begin(num int) {
	w.offsets = append(w.offsets, w.buf.Len())
	fmt.Fprintf(&w.buf, "%d 0 obj\n", num)
}

func (w *writer) object(num int, body string) {
	w.begin(num)
	w.buf.WriteString(body)
	w.buf.WriteString("\nendobj\n")
}

// stream writes object num as a stream of data, its dictionary entries
// besides /Length in dict.
func (w *writer) stream(num int, dict string, data []byte) {
	w.begin(num)
	fmt.Fprintf(&w.buf, "<< %s /Length %d >>\nstream\n", dict, len(data))
	w.buf.Write(data)
	w.buf.WriteString("\nendstream\nendobj\n")
}

// finish writes the cross-reference table and the trailer naming root.
func (w *writer) finish(root int) []byte {
	xref := w.buf.Len()
	fmt.Fprintf(&w.buf, "xref\n0 %d\n0000000000 65535 f \n", len(w.offsets)+1)
	for _, offset := range w.offsets {
		fmt.Fprintf(&w.buf, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&w.buf, "trailer\n<< /Size %d /Root %d 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(w.offsets)+1, root, xref)
	return w.buf.Bytes()
}
