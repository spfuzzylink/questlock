// Command contrast records compact model measurements on public synthetic cases.
// It has no access to the answer path, a publisher or a model endpoint.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/spfuzzylink/questlock/admission"
	"github.com/spfuzzylink/questlock/delegation"
	"github.com/spfuzzylink/questlock/examples/reuse-qualification/shadow"
	"github.com/spfuzzylink/questlock/inference"
)

func main() {
	if len(os.Args) == 3 && (os.Args[1] == "--report" || os.Args[1] == "--ridge-report" || os.Args[1] == "--guard-report") {
		if err := shadow.ReplayContrast(os.Stdout, os.Args[2], os.Args[1]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) != 5 || (os.Args[1] != "development" && os.Args[1] != "audit" && os.Args[1] != "ridge" && os.Args[1] != "guard") {
		fmt.Fprintln(os.Stderr, "contrast development|audit|ridge|guard PYTHON MODEL-DIRECTORY NEW-JSONL")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2], os.Args[3], os.Args[4]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(mode, python, root, path string) error {
	var cases []shadow.Case
	var err error
	repeats := 1
	if mode == "development" {
		cases, err = shadow.ContrastDevelopment()
	} else {
		load := shadow.ContrastCases
		if mode == "guard" {
			load = shadow.GuardCases
		} else if mode == "ridge" {
			load = shadow.RidgeCases
		}
		cases, err = load()
		repeats = 4
	}
	if err != nil {
		return err
	}
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer out.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	gate, err := delegation.NewResourceAdmission(delegation.ReuseAdmissionPolicy{MaxConcurrent: 1, MaxWaitMS: 180000}, admission.SystemSource())
	if err != nil {
		return err
	}
	start := time.Now()
	done, err := gate(ctx, inference.Spec{})
	if err != nil {
		return err
	}
	policy := shadow.StrictPolicy()
	if mode == "guard" {
		policy, err = shadow.GuardedPolicy()
		if err != nil {
			return err
		}
	} else if mode == "ridge" {
		policy, err = shadow.FittedPolicy()
		if err != nil {
			return err
		}
	}
	cmd := exec.CommandContext(ctx, python, "-I", filepath.Join("examples", "reuse-qualification", "shadow", "contrast", "encode.py"), root)
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	result, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	defer func() {
		if cmd.ProcessState == nil {
			cancel()
			_ = cmd.Wait()
		}
	}()
	reader := bufio.NewScanner(result)
	if !reader.Scan() || reader.Text() != "ready" {
		return errors.New("model preflight failed")
	}
	done()
	cold := time.Since(start).Microseconds()
	enc := json.NewEncoder(out)
	for r := 0; r < repeats; r++ {
		for _, c := range cases {
			if err := enc.Encode(map[string]any{"Begin": c.ID, "Repeat": r}); err != nil {
				return err
			}
			if err := out.Sync(); err != nil {
				return err
			}
			start := time.Now()
			release, err := gate(ctx, inference.Spec{})
			if err != nil {
				return err
			}
			wait := time.Since(start).Microseconds()
			request := func(v any) (json.RawMessage, error) {
				if err := json.NewEncoder(in).Encode(v); err != nil {
					return nil, err
				}
				if !reader.Scan() {
					return nil, errors.New("unconfirmed encoder measurement")
				}
				return json.RawMessage(reader.Bytes()), nil
			}
			var measured any
			if mode != "development" {
				measured, err = policy.ReadSequential(c, func(first, second string, qa bool) (shadow.Readout, int64, error) {
					kind := "nli"
					if qa {
						kind = "qa"
					}
					raw, err := request(map[string]any{"Pair": []string{first, second, kind}})
					var result struct {
						Value shadow.Readout
						RSS   int64
					}
					if err == nil {
						err = json.Unmarshal(raw, &result)
					}
					return result.Value, result.RSS, err
				})
			} else {
				measured, err = request(c)
			}
			release()
			if err != nil {
				return err
			}
			if err := enc.Encode(map[string]any{"Result": measured, "ColdUS": cold, "WaitUS": wait, "ElapsedUS": time.Since(start).Microseconds()}); err != nil {
				return err
			}
			cold = 0
			if err := out.Sync(); err != nil {
				return err
			}
		}
	}
	if err := in.Close(); err != nil {
		return err
	}
	if reader.Scan() || reader.Err() != nil {
		return errors.New("unexpected model output")
	}
	return cmd.Wait()
}
