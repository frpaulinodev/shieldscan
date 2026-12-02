package report

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"shieldscan/internal/scanner"
)

func sampleReport(n int) *scanner.Report {
	r := &scanner.Report{URL: "https://ejemplo.com", Score: 62, Grade: "D", ScannedAt: time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)}
	for i := 0; i < n; i++ {
		r.Findings = append(r.Findings, scanner.Finding{
			ID: fmt.Sprintf("x%d", i), Title: fmt.Sprintf("Falta cabecera número %d", i), Severity: []string{"high", "medium", "low"}[i%3],
			Detail: "No se envía la cabecera (importante) \\ año ñandú.", Fix: "Agrega la cabecera en el servidor.",
			Guides: map[string]string{"nginx": `add_header X "v" always;`, "apache": "línea 1\nlínea 2"}, Docs: "https://developer.mozilla.org/docs",
		})
	}
	r.Findings = append(r.Findings, scanner.Finding{ID: "tlsver", Title: "Versión de TLS", Severity: "ok", Detail: "TLS 1.3"})
	return r
}

// checkStructure valida cabecera, trailer y que cada offset del xref apunte a "N 0 obj".
func checkStructure(t *testing.T, pdf []byte) {
	t.Helper()
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4")) || !bytes.HasSuffix(pdf, []byte("%%EOF\n")) {
		t.Fatal("cabecera o trailer inválidos")
	}
	m := regexp.MustCompile(`startxref\n(\d+)\n`).FindSubmatch(pdf)
	if m == nil {
		t.Fatal("sin startxref")
	}
	xr, _ := strconv.Atoi(string(m[1]))
	if !bytes.HasPrefix(pdf[xr:], []byte("xref\n")) {
		t.Fatal("startxref no apunta a xref")
	}
	entries := regexp.MustCompile(`(?m)^(\d{10}) 00000 n $`).FindAllSubmatch(pdf[xr:], -1)
	if len(entries) == 0 {
		t.Fatal("xref vacío")
	}
	for i, e := range entries {
		off, _ := strconv.Atoi(string(e[1]))
		if !bytes.HasPrefix(pdf[off:], []byte(fmt.Sprintf("%d 0 obj", i+1))) {
			t.Fatalf("offset del objeto %d incorrecto", i+1)
		}
	}
}

func TestPDFStructureAndContent(t *testing.T) {
	pdf, err := PDF(sampleReport(3), Branding{})
	if err != nil {
		t.Fatal(err)
	}
	checkStructure(t, pdf)
	s := string(pdf)
	for _, want := range []string{"62/100", "Nota D", "ejemplo.com", `\(importante\)`, `\\ a\361o`, "by FR", "Lo arreglo por ti", "[ALTO]", "Versi\\363n de TLS"} {
		if !strings.Contains(s, want) {
			t.Errorf("falta %q en el PDF", want)
		}
	}
	if strings.Index(s, "[ALTO]") > strings.Index(s, "[BAJO]") {
		t.Error("los hallazgos deben ir ordenados por severidad")
	}
}

func TestPDFPaginates(t *testing.T) {
	pdf, err := PDF(sampleReport(40), Branding{})
	if err != nil {
		t.Fatal(err)
	}
	checkStructure(t, pdf)
	if n := bytes.Count(pdf, []byte("/Type /Page ")); n < 2 {
		t.Fatalf("esperaba varias páginas, hay %d", n)
	}
	if !strings.Contains(string(pdf), "de "+strconv.Itoa(bytes.Count(pdf, []byte("/Type /Page ")))) {
		t.Error("el pie debe indicar el total de páginas")
	}
}

func jpegBytes(t *testing.T, gray bool) []byte {
	t.Helper()
	var img image.Image = image.NewRGBA(image.Rect(0, 0, 200, 80))
	if gray {
		img = image.NewGray(image.Rect(0, 0, 200, 80))
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestAgencyBranding(t *testing.T) {
	for _, gray := range []bool{false, true} {
		pdf, err := PDF(sampleReport(2), Branding{Name: "Agencia (Norte)", Color: [3]float64{0.5, 0.1, 0.8}, LogoJPEG: jpegBytes(t, gray)})
		if err != nil {
			t.Fatal(err)
		}
		checkStructure(t, pdf)
		s := string(pdf)
		if !strings.Contains(s, `Agencia \(Norte\)`) || !strings.Contains(s, "/DCTDecode") || !strings.Contains(s, "/Im1 Do") {
			t.Fatalf("marca o logo ausentes (gray=%v)", gray)
		}
		if strings.Contains(s, "Lo arreglo por ti") {
			t.Error("una marca personalizada no debe llevar el CTA de FRPROGRAMITY")
		}
	}
}

func TestInvalidLogo(t *testing.T) {
	var p bytes.Buffer
	_ = png.Encode(&p, image.NewRGBA(image.Rect(0, 0, 4, 4)))
	for name, data := range map[string][]byte{"png": p.Bytes(), "basura": []byte("no soy una imagen"), "grande": make([]byte, maxLogoBytes+1)} {
		if _, err := PDF(sampleReport(1), Branding{LogoJPEG: data}); err == nil {
			t.Errorf("%s: debía rechazarse", name)
		}
	}
}

func TestEscapeAndWrap(t *testing.T) {
	if got := escape("a(b)c\\d\n€—ü日"); got != `a\(b\)c\\d \200\227\374?` {
		t.Fatalf("escape = %q", got)
	}
	lines := wrap(strings.Repeat("x", 25)+" hola mundo", 10)
	if len(lines) != 4 || lines[0] != "xxxxxxxxxx" {
		t.Fatalf("wrap = %q", lines)
	}
	if len(wrap("", 10)) != 1 {
		t.Fatal("wrap vacío debe devolver una línea")
	}
}
