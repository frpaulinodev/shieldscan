package badge

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestSVGGrades(t *testing.T) {
	for g, c := range gradeColor {
		s := string(SVG(g, true))
		if !strings.Contains(s, "nota "+g) || !strings.Contains(s, c) || !strings.Contains(s, "Protegido por ShieldScan") {
			t.Errorf("badge %s incompleto: %s", g, s)
		}
		var v struct{ XMLName xml.Name }
		if err := xml.Unmarshal([]byte(s), &v); err != nil {
			t.Errorf("SVG %s no es XML válido: %v", g, err)
		}
	}
}

func TestSVGUnknown(t *testing.T) {
	for _, tc := range []struct {
		g     string
		known bool
	}{{"A", false}, {"", true}, {`"><script>alert(1)</script>`, true}} {
		s := string(SVG(tc.g, tc.known))
		if !strings.Contains(s, "sin verificar") || strings.Contains(s, "<script") {
			t.Errorf("caso %+v: %s", tc, s)
		}
	}
}

func TestValid(t *testing.T) {
	if !Valid("A") || Valid("Z") || Valid("") {
		t.Fatal("Valid incorrecto")
	}
}
