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
	raw := flag.Bool("json", false, "export the full retrieval grid and audit decisions")
	dir := flag.String("trace", "", "directory with trace.json and grades.json")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments")
	}
	s, err := shadow.Load()
	if err != nil {
		return err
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
