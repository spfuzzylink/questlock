package shadow

import (
	"bytes"
	"testing"

	"github.com/spfuzzylink/questlock/semantic"
)

func TestJointFrontier(t *testing.T) {
	s, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := ExportAudit(&buf, s, retained); err != nil {
		t.Fatal(err)
	}
	plan, err := semantic.ReadAudit(&buf)
	if err != nil {
		t.Fatal(err)
	}
	report, err := semantic.AuditReuse(plan)
	if err != nil {
		t.Fatal(err)
	}
	m := report.Total
	if report.Status != "blocked" || report.NeededPerGroup != 561 || len(report.Groups) != 14 || m.Targets != 56 || m.Permitted != 54 || m.First != 14 || m.Eligible != 25 || m.Proposed != 17 || m.Wrong != 6 || m.Missed != 14 || m.Regressions != 9 || m.FreshOK != 41 || m.PolicyOK != 34 || m.Fresh != 122530 || m.Policy != 215639 || m.Unconstrained != 1600 || m.MaxProfitable != 7 || m.Required != 12 || m.GrossUpper == nil || *m.GrossUpper != -2790 {
		t.Fatal(m)
	}
	impossible := 0
	for _, g := range report.Groups {
		if g.GrossUpper == nil {
			impossible++
		}
	}
	if impossible != 2 {
		t.Fatal(impossible)
	}
}
