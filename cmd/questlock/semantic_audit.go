package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spfuzzylink/questlock/semantic"
)

func auditExample() semantic.AuditPlan {
	return semantic.AuditPlan{
		Population: "synthetic", Accounting: "complete", CoverageBPS: 0, Cap: 500, Groups: []string{"support"},
		Rows: []semantic.AuditRow{
			{ID: "one", Cluster: "north", Group: "support", State: "current", Truth: "A", Action: "A", FreshOK: true, Fresh: 160, Check: 80, Extra: 5},
			{ID: "two", Cluster: "south", Group: "support", State: "current", Truth: "clarify", Action: "B", FreshOK: true, Fresh: 110, Check: 95, Extra: 50},
			{ID: "three", Cluster: "south", Group: "support", State: "expired", Truth: "fresh", Action: "skip", FreshOK: true, Fresh: 140},
		},
	}
}

func semanticAudit(args []string, stdin io.Reader, out, diagnostics io.Writer) error {
	f := flag.NewFlagSet("semantic audit", flag.ContinueOnError)
	f.SetOutput(diagnostics)
	input := f.String("input", "", "redacted JSON plan or - for stdin (offline)")
	demo := f.Bool("demo", false, "audit a synthetic example")
	example := f.Bool("example", false, "print an editable example JSON plan")
	raw := f.Bool("json", false, "emit the full report as JSON")
	if err := f.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return errors.New("invalid audit flags")
	}
	choices := 0
	for _, selected := range []bool{*demo, *example, *input != ""} {
		if selected {
			choices++
		}
	}
	if f.NArg() != 0 || choices != 1 || *example && *raw {
		return errors.New("choose one of --demo, --example or --input PATH")
	}
	p := auditExample()
	if *example {
		return writeModelJSON(out, p)
	}
	if *input != "" {
		r := stdin
		if *input != "-" {
			file, err := os.Open(*input)
			if err != nil {
				return errors.New("cannot open audit plan")
			}
			defer file.Close()
			r = file
		}
		var err error
		p, err = semantic.ReadAudit(r)
		if err != nil {
			return err
		}
	}
	report, err := semantic.AuditReuse(p)
	if err != nil {
		return err
	}
	if *raw {
		return writeModelJSON(out, report)
	}
	var buf strings.Builder
	m := report.Total
	fmt.Fprintf(&buf, "Reuse audit • %s • %s\nShadow only. No answer served.\n\n", p.Population, report.Status)
	fmt.Fprintf(&buf, "%d of %d targets are eligible. Best gross savings with no minimum: %d units.\n", m.Eligible, m.Targets, m.Unconstrained)
	if p.CoverageBPS > 0 {
		fmt.Fprintf(&buf, "The plan requests %.2f%% coverage, or %d valid reuses.\n", float64(p.CoverageBPS)/100, m.Required)
		if m.GrossUpper == nil {
			fmt.Fprintln(&buf, "No subset reaches the pooled coverage target.")
		} else {
			fmt.Fprintf(&buf, "Best possible gross savings at that coverage: %d units before overhead.\n", *m.GrossUpper)
		}
	}
	fmt.Fprintf(&buf, "At most %d valid reuses could save work before overhead.\n", m.MaxProfitable)
	if m.Proposed == 0 {
		fmt.Fprintln(&buf, "No proposed reuses. Conditional error is undefined.")
	} else {
		fmt.Fprintf(&buf, "Wrong proposals: %d/%d.\n", m.Wrong, m.Proposed)
	}
	fmt.Fprintf(&buf, "Missed valid opportunities: %d. Regressions: %d.\n", m.Missed, m.Regressions)
	fmt.Fprintf(&buf, "Fresh: %d units, %d/%d correct. Shadow: %d units, %d/%d correct.\n", m.Fresh, m.FreshOK, m.Permitted, m.Policy, m.PolicyOK, m.Permitted)
	if m.FreshPerOK != nil && m.PolicyPerOK != nil {
		fmt.Fprintf(&buf, "Cost per correct outcome: %.2f fresh, %.2f shadow.\n", *m.FreshPerOK, *m.PolicyPerOK)
	}
	fmt.Fprintf(&buf, "Planning minimum per group: %d independent proposals with zero errors.\n", report.NeededPerGroup)
	for _, reason := range report.Reasons {
		if !strings.HasPrefix(reason, "group:") {
			fmt.Fprintln(&buf, reason)
		}
	}
	fmt.Fprintln(&buf, "Group bounds assume representative, independent first observations.")
	for _, name := range p.Groups {
		group := report.Groups[name]
		fmt.Fprintf(&buf, "%s • %d proposals on first cluster observations", name, group.FirstReturns)
		if group.ErrorUpper != nil {
			fmt.Fprintf(&buf, " • error upper bound %.6g%%", 100**group.ErrorUpper)
		} else {
			fmt.Fprint(&buf, " • zero-error bound unavailable")
		}
		if group.SavingsLower != nil {
			fmt.Fprintf(&buf, " • savings lower bound %.6g units per first request", *group.SavingsLower)
		} else {
			fmt.Fprint(&buf, " • savings bound unavailable")
		}
		if len(group.Reasons) > 0 {
			fmt.Fprintf(&buf, " • %s", strings.Join(group.Reasons, ", "))
		}
		fmt.Fprintln(&buf)
	}
	if len(p.Groups) > 1 && len(m.Reasons) > 0 {
		fmt.Fprintf(&buf, "Pooled • %s\n", strings.Join(m.Reasons, ", "))
	}
	_, err = io.WriteString(out, buf.String())
	return err
}
