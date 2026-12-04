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
