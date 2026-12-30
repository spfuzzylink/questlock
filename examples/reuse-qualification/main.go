package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Check the frozen runtime before each observation, including controls. Each
// adapter additionally checks its own installed weights around generation.
func checkRuntime(ctx context.Context, address string) error {
	client := http.Client{
		Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	get := func(path string, out any) error {
		req, err := http.NewRequestWithContext(ctx, "GET", address+path, nil)
		if err != nil {
			return err
		}
		res, err := client.Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			return errors.New("metadata unavailable")
		}
		return json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(out)
	}
	var v struct{ Version string }
	var tags struct {
		Models []struct{ Name, Digest string }
	}
	if get("/api/version", &v) != nil || v.Version != "0.40.3" || get("/api/tags", &tags) != nil {
		return errors.New("runtime unavailable or changed")
	}
	for name, digest := range map[string]string{model: weights, embedModel: embedWeights} {
		n := 0
		for _, m := range tags.Models {
			if m.Name == name {
				if m.Digest != digest {
					return errors.New("frozen local weights changed")
				}
				n++
			}
		}
		if n != 1 {
			return errors.New("frozen local weights unavailable")
		}
	}
	return nil
}

func run(args []string) error {
	if len(args) == 2 && (args[0] == "--contrast-live" || args[0] == "--ridge-live" || args[0] == "--guard-live" || args[0] == "--guard-remaining") {
		return liveContrast(args[1], args[0])
	}
	if len(args) == 2 && args[0] == "--shadow-live" {
		return liveStudy(args[1])
	}
	cs, err := cases()
	if err != nil {
		return err
	}
	if len(args) == 2 && (args[0] == "--live-layout" || args[0] == "--layout-report" || args[0] == "--live-bound" || args[0] == "--bound-report") {
		load := layoutCases
		if args[0] == "--live-bound" || args[0] == "--bound-report" {
			load = boundCases
		}
		cs, err := load()
		if err != nil {
			return err
		}
		if args[0] == "--live-layout" || args[0] == "--live-bound" {
			return live(args[1], cs)
		}
		e, err := readEvidence(args[1], cs)
		if err != nil {
			return err
		}
		return intentReport(os.Stdout, cs, e)
	}
	if len(args) == 2 && args[0] == "--intent-report" {
		cs, err := intentCases()
		if err != nil {
			return err
		}
		e, err := readEvidence(args[1], cs)
		if err != nil {
			return err
		}
		return intentReport(os.Stdout, cs, e)
	}
	if len(args) == 2 && args[0] == "--live-intent" {
		cs, err := intentCases()
		if err != nil {
			return err
		}
		return live(args[1], cs)
	}
	if len(args) == 2 && args[0] == "--body-report" {
		cs, err := bodyCases()
		if err != nil {
			return err
		}
		e, err := readEvidence(args[1], cs)
		if err != nil {
			return err
		}
		return bodyReport(os.Stdout, cs, e)
	}
	if len(args) == 2 && args[0] == "--live-body" {
		cs, err := bodyCases()
		if err != nil {
			return err
		}
		return live(args[1], cs)
	}
	if len(args) == 2 && args[0] == "--live-selector" {
		fresh, err := freshCases()
		if err != nil {
			return err
		}
		return live(args[1], fresh)
	}
	if len(args) == 0 {
		if _, err := boundCases(); err != nil {
			return err
		}
		if _, err := layoutCases(); err != nil {
			return err
		}
		if _, err := intentCases(); err != nil {
			return err
		}
		if _, err := bodyCases(); err != nil {
			return err
		}
		if _, err := freshCases(); err != nil {
			return err
		}
		fmt.Println("Offline validation passed. See plan.md (--live, --report), selector-plan.md (--live-selector, --selector-report), body-plan.md (--live-body, --body-report) intent-plan.md (--live-intent, --intent-report) layout-plan.md (--live-layout, --layout-report) and bound-plan.md (--live-bound, --bound-report).")
		return nil
	}
	if len(args) == 2 && args[0] == "--live" {
		return live(args[1], cs)
	}
	if len(args) == 2 && args[0] == "--selector-report" {
		fresh, err := freshCases()
		if err != nil {
			return err
		}
		e, err := readEvidence(args[1], fresh)
		if err != nil {
			return err
		}
		return selectorReport(os.Stdout, fresh, e)
	}
	if len(args) == 2 && args[0] == "--report" {
		e, err := readEvidence(args[1], cs)
		if err != nil {
			return err
		}
		return report(os.Stdout, cs, e.Rows, e.Wall)
	}
	return errors.New("invalid arguments")
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
