// This command replays the locked lexical and learned retrieval probes offline.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spfuzzylink/questlock/examples/reuse-qualification/shadow"
)

func main() {
	if len(os.Args) > 2 || len(os.Args) == 2 && os.Args[1] != "--json" {
		fmt.Fprintln(os.Stderr, "usage: go run ./examples/reuse-qualification/shadow/cmd [--json]")
		os.Exit(2)
	}
	s, err := shadow.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	r := shadow.Score(s, nil)
	if len(os.Args) == 2 {
		if err := json.NewEncoder(os.Stdout).Encode(r); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	shadow.Summary(os.Stdout, r)
}
