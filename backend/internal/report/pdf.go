// Package report genera el informe PDF de un escaneo, sin dependencias externas. by FR · FRPROGRAMITY
package report

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg" // registra el decodificador para leer las dimensiones del logo
	"sort"
	"strings"

	"shieldscan/internal/scanner"
)

const (
	pageW, pageH = 595.0, 842.0
	margin       = 50.0
	maxLogoBytes = 1 << 20
)

// Branding personaliza el informe. El valor cero es la marca ShieldScan (plan Pro);
// Name, Color y LogoJPEG solo deben llenarse para el plan Agency.
type Branding struct {
	Name     string     // por defecto "ShieldScan"
	Color    [3]float64 // RGB 0-1; por defecto el verde del escudo
	LogoJPEG []byte     // opcional; solo JPEG (gris o color)
}

// IsCustom indica si la marca fue personalizada.
func (b Branding) IsCustom() bool {
	return b.Name != "" || b.Color != [3]float64{} || len(b.LogoJPEG) > 0
}

var sevColor = map[string][3]float64{
	"high": {0.851, 0.176, 0.294}, "medium": {0.878, 0.416, 0.071},
	"low": {0.788, 0.541, 0}, "ok": {0, 0.639, 0.478},
}

var sevLabel = map[string]string{"high": "ALTO", "medium": "MEDIO", "low": "BAJO", "ok": "OK"}
var sevOrder = map[string]int{"high": 0, "medium": 1, "low": 2, "ok": 3}

type font struct {
	name  string // nombre de recurso (/F1…)
	width float64
}

var (
	helv  = font{"F1", 0.52} // ancho medio aproximado (por exceso) de Helvetica
	bold  = font{"F2", 0.56}
	mono  = font{"F3", 0.60} // Courier es monoespaciada
	white = [3]float64{1, 1, 1}
	ink   = [3]float64{0.08, 0.10, 0.18}
	grey  = [3]float64{0.40, 0.43, 0.50}
)

type builder struct {
	pages []*bytes.Buffer
	cur   *bytes.Buffer
	y     float64
}

func (d *builder) newPage() {
	d.cur = &bytes.Buffer{}
	d.pages = append(d.pages, d.cur)
	d.y = pageH - margin
}

func (d *builder) ensure(h float64) {
	if d.y-h < margin+20 {
		d.newPage()
	}
}

func (d *builder) rect(x, y, w, h float64, c [3]float64) {
	fmt.Fprintf(d.cur, "%.3f %.3f %.3f rg %.2f %.2f %.2f %.2f re f\n", c[0], c[1], c[2], x, y, w, h)
}

func (d *builder) textAt(f font, size float64, c [3]float64, x, y float64, s string) {
	fmt.Fprintf(d.cur, "BT %.3f %.3f %.3f rg /%s %.1f Tf %.2f %.2f Td (%s) Tj ET\n", c[0], c[1], c[2], f.name, size, x, y, escape(s))
}

// para escribe texto con salto de línea automático y avanza el cursor.
func (d *builder) para(f font, size float64, c [3]float64, indent float64, s string) {
	maxChars := int((pageW - 2*margin - indent) / (size * f.width))
	for _, raw := range strings.Split(s, "\n") {
		for _, line := range wrap(raw, maxChars) {
			d.ensure(size + 3)
			d.textAt(f, size, c, margin+indent, d.y-size, line)
			d.y -= size + 3
		}
	}
}

// wrap parte por palabras; las palabras más largas que la línea se cortan.
func wrap(s string, max int) []string {
	if max < 8 {
		max = 8
	}
	var out []string
	line := ""
	for _, w := range strings.Fields(s) {
		for len([]rune(w)) > max {
			r := []rune(w)
			if line != "" {
				out = append(out, line)
				line = ""
			}
			out = append(out, string(r[:max]))
			w = string(r[max:])
		}
		switch {
		case line == "":
			line = w
		case len([]rune(line))+1+len([]rune(w)) <= max:
			line += " " + w
		default:
			out = append(out, line)
			line = w
		}
	}
	if line != "" || len(out) == 0 {
		out = append(out, line)
	}
	return out
}

// escape convierte a WinAnsi (cp1252) y escapa los delimitadores de cadena PDF.
func escape(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '(' || r == ')' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r >= 0x20 && r < 0x7f:
			b.WriteRune(r)
		case r >= 0xa0 && r <= 0xff:
			fmt.Fprintf(&b, "\\%03o", r)
		case r == '—':
			b.WriteString("\\227")
		case r == '–':
			b.WriteString("\\226")
		case r == '€':
			b.WriteString("\\200")
		case r == '“' || r == '”':
			b.WriteString("\\042")
		case r == '‘' || r == '’':
			b.WriteString("\\047")
		case r == '\n' || r == '\t':
			b.WriteByte(' ')
		default:
			b.WriteByte('?')
		}
	}
	return b.String()
}

type logo struct {
	data         []byte
	w, h         int
	colorSpace   string
	drawW, drawH float64
}

func loadLogo(jpg []byte) (*logo, error) {
	if len(jpg) == 0 {
		return nil, nil
	}
	if len(jpg) > maxLogoBytes {
		return nil, errors.New("el logo supera 1 MB")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(jpg))
	if err != nil || format != "jpeg" {
		return nil, errors.New("el logo debe ser un JPEG válido")
	}
	l := &logo{data: jpg, w: cfg.Width, h: cfg.Height}
	switch cfg.ColorModel {
	case color.YCbCrModel:
		l.colorSpace = "DeviceRGB"
	case color.GrayModel:
		l.colorSpace = "DeviceGray"
	default:
		return nil, errors.New("el logo JPEG debe ser RGB o escala de grises")
	}
	if l.w <= 0 || l.h <= 0 {
		return nil, errors.New("el logo tiene dimensiones inválidas")
	}
	scale := min(130/float64(l.w), 50/float64(l.h))
	l.drawW, l.drawH = float64(l.w)*scale, float64(l.h)*scale
	return l, nil
}

// PDF genera el informe de un escaneo.
func PDF(rep *scanner.Report, b Branding) ([]byte, error) {
	lg, err := loadLogo(b.LogoJPEG)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(b.Name)
	if name == "" {
		name = "ShieldScan"
	}
	primary := b.Color
	if primary == [3]float64{} {
		primary = [3]float64{0, 0.702, 0.525}
	}

	d := &builder{}
	d.newPage()
	d.header(name, primary, lg)
	d.summary(rep)
	bad, good := splitFindings(rep.Findings)
	d.badFindings(bad)
	d.goodFindings(good)
	if !b.IsCustom() && rep.Score < 80 {
		d.y -= 12
		d.ensure(50)
		d.para(bold, 11, ink, 0, "¿No quieres arreglarlo tú?")
		d.para(helv, 10, ink, 0, "Con el servicio \"Lo arreglo por ti\", FRPROGRAMITY corrige estos fallos por un precio fijo.")
	}

	// Pie de página en todas las hojas.
	for i, p := range d.pages {
		d.cur = p
		d.textAt(helv, 8, grey, margin, 28, fmt.Sprintf("Generado con ShieldScan · by FR · FRPROGRAMITY  —  %s  —  página %d de %d", name, i+1, len(d.pages)))
	}
	return assemble(d.pages, lg), nil
}

func (d *builder) header(name string, primary [3]float64, lg *logo) {
	d.rect(0, pageH-95, pageW, 95, primary)
	d.textAt(bold, 22, white, margin, pageH-48, name)
	d.textAt(helv, 11, white, margin, pageH-68, "Informe de seguridad web")
	if lg != nil {
		d.rect(pageW-margin-lg.drawW-8, pageH-95+(95-lg.drawH)/2-4, lg.drawW+16, lg.drawH+8, white)
		fmt.Fprintf(d.cur, "q %.2f 0 0 %.2f %.2f %.2f cm /Im1 Do Q\n", lg.drawW, lg.drawH, pageW-margin-lg.drawW, pageH-95+(95-lg.drawH)/2)
	}
	d.y = pageH - 95 - 24
}

func (d *builder) summary(rep *scanner.Report) {
	d.para(bold, 14, ink, 0, rep.URL)
	d.para(helv, 9, grey, 0, "Escaneado el "+rep.ScannedAt.UTC().Format("02/01/2006 15:04")+" UTC")
	d.y -= 8
	gc := sevColor["ok"]
	switch {
	case rep.Score < 65:
		gc = sevColor["high"]
	case rep.Score < 90:
		gc = sevColor["medium"]
	}
	d.ensure(50)
	d.textAt(bold, 40, gc, margin, d.y-38, fmt.Sprintf("%d/100", rep.Score))
	d.textAt(bold, 40, gc, margin+170, d.y-38, "Nota "+rep.Grade)
	d.y -= 56
	counts := map[string]int{}
	for _, f := range rep.Findings {
		counts[f.Severity]++
	}
	d.para(helv, 10, ink, 0, fmt.Sprintf("Alto: %d   Medio: %d   Bajo: %d   OK: %d", counts["high"], counts["medium"], counts["low"], counts["ok"]))
	d.y -= 10
}

func splitFindings(all []scanner.Finding) (bad, good []scanner.Finding) {
	for _, f := range all {
		if f.Severity == "ok" {
			good = append(good, f)
		} else {
			bad = append(bad, f)
		}
	}
	sort.SliceStable(bad, func(i, j int) bool { return sevOrder[bad[i].Severity] < sevOrder[bad[j].Severity] })
	return bad, good
}

func (d *builder) badFindings(bad []scanner.Finding) {
	if len(bad) > 0 {
		d.para(bold, 13, ink, 0, "Qué corregir")
		d.y -= 4
	}
	for _, f := range bad {
		d.ensure(60)
		c := sevColor[f.Severity]
		d.rect(margin, d.y-14, 3, 14, c)
		d.textAt(bold, 11, c, margin+8, d.y-11, "["+sevLabel[f.Severity]+"]")
		d.para(bold, 11, ink, 60, f.Title)
		d.para(helv, 10, ink, 8, f.Detail)
		if f.Fix != "" {
			d.para(bold, 10, ink, 8, "Cómo arreglarlo: "+f.Fix)
		}
		for _, p := range []string{"nginx", "apache", "cloudflare", "vercel", "wordpress"} {
			if g := f.Guides[p]; g != "" {
				d.para(mono, 7.5, grey, 14, p+": "+g)
			}
		}
		if f.Docs != "" {
			d.para(helv, 8.5, grey, 8, "Documentación: "+f.Docs)
		}
		d.y -= 8
	}
}

func (d *builder) goodFindings(good []scanner.Finding) {
	if len(good) == 0 {
		return
	}
	d.ensure(40)
	d.para(bold, 13, ink, 0, "Chequeos superados")
	d.y -= 2
	for _, f := range good {
		d.para(helv, 10, sevColor["ok"], 0, "OK  "+f.Title)
	}
}

// assemble escribe el archivo PDF con su tabla xref.
func assemble(pages []*bytes.Buffer, lg *logo) []byte {
	var out bytes.Buffer
	var offs []int
	obj := func(body string) {
		offs = append(offs, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", len(offs), body)
	}
	out.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")

	// 1 catálogo, 2 páginas, 3-5 fuentes, 6 logo (siempre se reserva el hueco para fijar los números).
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	kids := make([]string, len(pages))
	for i := range pages {
		kids[i] = fmt.Sprintf("%d 0 R", 7+2*i)
	}
	obj(fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", len(pages), strings.Join(kids, " ")))
	for _, f := range []string{"Helvetica", "Helvetica-Bold", "Courier"} {
		obj("<< /Type /Font /Subtype /Type1 /BaseFont /" + f + " /Encoding /WinAnsiEncoding >>")
	}
	if lg != nil {
		offs = append(offs, out.Len())
		fmt.Fprintf(&out, "6 0 obj\n<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /%s /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n", lg.w, lg.h, lg.colorSpace, len(lg.data))
		out.Write(lg.data)
		out.WriteString("\nendstream\nendobj\n")
	} else {
		obj("null")
	}
	res := "<< /Font << /F1 3 0 R /F2 4 0 R /F3 5 0 R >>"
	if lg != nil {
		res += " /XObject << /Im1 6 0 R >>"
	}
	res += " >>"
	for i, p := range pages {
		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.0f %.0f] /Resources %s /Contents %d 0 R >>", pageW, pageH, res, 8+2*i))
		offs = append(offs, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n<< /Length %d >>\nstream\n", len(offs), p.Len())
		out.Write(p.Bytes())
		out.WriteString("endstream\nendobj\n")
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offs)+1)
	for _, o := range offs {
		fmt.Fprintf(&out, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offs)+1, xref)
	return out.Bytes()
}
