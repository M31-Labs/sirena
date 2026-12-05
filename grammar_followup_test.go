package sirena_test

import (
	"strings"
	"testing"

	"m31labs.dev/sirena"
)

func TestParseReportsBrokenSyntaxAndRetainsSiblings(t *testing.T) {
	src := "service api\n@@@broken@@@\ndatabase db\n"
	doc, err := sirena.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	elements := doc.Systems[0].Elements
	if len(elements) != 2 || elements[0].Name != "api" || elements[1].Name != "db" {
		t.Fatalf("valid declarations were dropped: %+v", elements)
	}
	for _, diag := range doc.Diagnostics() {
		if diag.Code == "SIR-PARSE-RECOVERABLE" && diag.Severity == sirena.SeverityError &&
			diag.Range.Start >= 0 && diag.Range.End <= len(src) &&
			strings.Contains(src[diag.Range.Start:diag.Range.End], "broken") {
			return
		}
	}
	t.Fatalf("missing source-backed recovery finding: %+v", doc.Diagnostics())
}

func TestGrammarAllowsTrailingCommasInLists(t *testing.T) {
	src := `service api @override(label,) {
  label: "API"
  tags: [edge, stateless,]
}
view "system" {
  include: [service "api",]
  layout { pin: {"api": center,} }
}
`
	doc, err := sirena.Parse([]byte(src))
	if err != nil || len(doc.Diagnostics()) != 0 {
		t.Fatalf("trailing comma syntax failed: %v, %+v", err, doc.Diagnostics())
	}
	if len(doc.Systems[0].Elements) != 1 || len(doc.Views) != 1 || len(doc.Views[0].Include) != 1 {
		t.Fatalf("trailing comma lost a declaration: %+v", doc)
	}
}

func TestParseAndPrintShortDecimalMetadata(t *testing.T) {
	src := []byte("service api { opacity: .5 offset: -.25e-1 }\n")
	doc, err := sirena.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Diagnostics()) != 0 || len(doc.Systems) != 1 || len(doc.Systems[0].Elements) != 1 {
		t.Fatalf("short decimal: %v", doc.Diagnostics())
	}
	meta := doc.Systems[0].Elements[0].Metadata
	for key, want := range map[string]float64{"opacity": 0.5, "offset": -0.025} {
		if got, ok := meta[key].(sirena.Number); !ok || got.Value != want {
			t.Errorf("%s = %#v, want %v", key, meta[key], want)
		}
	}
	formatted, err := sirena.Format(src)
	if err != nil || !strings.Contains(string(formatted), "opacity: 0.5") || !strings.Contains(string(formatted), "offset: -0.025") {
		t.Fatalf("formatted = %q, %v", formatted, err)
	}
}
