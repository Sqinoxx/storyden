package ocr

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func makePagesPDF(pages int) []byte {
	kids := make([]string, pages)
	for i := range kids {
		kids[i] = fmt.Sprintf("%d 0 R", i+3)
	}
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), pages),
	}
	for range pages {
		objects = append(objects, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] >>")
	}

	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects)+1)
	for i, obj := range objects {
		offsets[i+1] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for i := 1; i <= len(objects); i++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF", len(objects)+1, xref)
	return buf.Bytes()
}

func TestParsePdfinfoPages(t *testing.T) {
	r := require.New(t)

	n, err := parsePdfinfoPages([]byte("Title:          Altklausur\nPages:          12\nEncrypted:      no\n"))
	r.NoError(err)
	r.Equal(12, n)

	_, err = parsePdfinfoPages([]byte("Title: x\n"))
	r.Error(err)
}

func TestPDFPageCount(t *testing.T) {
	r := require.New(t)

	n, err := PDFPageCount(context.Background(), makePagesPDF(3))
	r.NoError(err)
	r.Equal(3, n)

	n, err = pdfPagesInProcess(makePagesPDF(5))
	r.NoError(err)
	r.Equal(5, n)

	_, err = PDFPageCount(context.Background(), []byte("not a pdf"))
	r.Error(err)
}
