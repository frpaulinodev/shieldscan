// Package badge genera el SVG público "Protegido por ShieldScan". by FR · FRPROGRAMITY
package badge

import "fmt"

var gradeColor = map[string]string{
	"A": "#00A37A", "B": "#5CAA2F", "C": "#C98A00", "D": "#E06A12", "F": "#D92D4B",
}

const (
	unknownColor = "#6B7280"
	leftColor    = "#141A2E"
	charW        = 6.4 // ancho medio por carácter a 11 px (Verdana/DejaVu), con holgura
)

// Valid indica si es una nota que se puede mostrar.
func Valid(grade string) bool { _, ok := gradeColor[grade]; return ok }

// SVG devuelve el badge. Si grade no es A-F (o known es false) muestra "sin verificar".
// Solo se interpolan textos fijos o una letra de una lista cerrada: no hay inyección posible.
func SVG(grade string, known bool) []byte {
	left := "Protegido por ShieldScan"
	right, color := "sin verificar", unknownColor
	if c, ok := gradeColor[grade]; ok && known {
		right, color = "nota "+grade, c
	}
	lw := int(float64(len(left))*charW) + 16
	rw := int(float64(len(right))*charW) + 16
	w := lw + rw
	label := left + ": " + right
	return []byte(fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" width="%[1]d" height="22" role="img" aria-label="%[2]s">`+
			`<title>%[2]s</title>`+
			`<rect width="%[3]d" height="22" rx="4" fill="%[4]s"/>`+
			`<rect x="%[3]d" width="%[5]d" height="22" rx="4" fill="%[6]s"/>`+
			`<rect x="%[3]d" width="6" height="22" fill="%[6]s"/>`+
			`<g fill="#fff" font-family="Verdana,DejaVu Sans,sans-serif" font-size="11" text-anchor="middle">`+
			`<text x="%[7]d" y="15">%[8]s</text><text x="%[9]d" y="15" font-weight="bold">%[10]s</text></g></svg>`,
		w, label, lw, leftColor, rw, color, lw/2, left, lw+rw/2, right))
}
