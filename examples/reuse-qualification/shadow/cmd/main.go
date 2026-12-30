// This command replays the locked retrieval probes and redacted evidence offline.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/spfuzzylink/questlock/examples/reuse-qualification/shadow"
)

func run() error {
	audit := flag.Bool("audit", false, "export the first joint profile for questlock semantic audit (requires --trace)")
	raw := flag.Bool("json", false, "export the full retrieval grid and audit decisions")
	dir := flag.String("trace", "", "directory with trace.json and grades.json")
	risk := flag.Bool("risk", false, "test all operating points offline (optional --trace)")
	stages := flag.String("stages", "", "replay the matched waterfront stages from the specified directory")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments")
	}
	if *stages != "" {
		if *audit || *raw || *dir != "" || *risk {
			return fmt.Errorf("--stages must be used alone")
		}
		return shadow.FocusedStages(os.Stdout, *stages)
	}
	if *risk {
		if *audit || *raw {
			return fmt.Errorf("--risk accepts only --trace")
		}
		return shadow.ReplayRisk(os.Stdout, *dir)
	}
	s, err := shadow.Load()
	if err != nil {
		return err
	}
	if *audit {
		if *dir == "" || *raw {
			return fmt.Errorf("--audit requires only --trace")
		}
		return shadow.ExportAudit(os.Stdout, s, *dir)
	}
	if *dir != "" {
		return shadow.Replay(os.Stdout, s, *dir, *raw)
	}
	r := shadow.Score(s, nil)
	if *raw {
		return json.NewEncoder(os.Stdout).Encode(r)
	}
	shadow.Summary(os.Stdout, r)
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
