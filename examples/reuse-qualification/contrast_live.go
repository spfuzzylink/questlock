package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spfuzzylink/questlock/admission"
	"github.com/spfuzzylink/questlock/examples/reuse-qualification/shadow"
)

// The blind comparison needs only measured fresh work and its exact replay.
// Keep the answer text in the private journal, outside this export.
type contrastTrace = shadow.ContrastFresh

func contrastPlan(cases []shadow.Case) contrastTrace {
	plan := shadow.Plan(shadow.Study{Audit: cases})
	for i := range plan.Attempts {
		plan.Attempts[i].Joint.Status = "blocked"
	}
	return contrastTrace{Attempts: plan.Attempts, WallMS: plan.WallMS}
}

func liveContrast(dir, mode string) error {
	if !filepath.IsAbs(dir) {
		return errors.New("use a new absolute private directory")
	}
	load := shadow.ContrastCases
	if mode == "--guard-live" || mode == "--guard-remaining" {
		load = shadow.GuardCases
	} else if mode == "--ridge-live" {
		load = shadow.RidgeCases
	}
	cases, err := load()
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	deadline := minTime(now.Add(2*time.Hour), now.Truncate(24*time.Hour).Add(24*time.Hour-time.Minute))
	ctx, stop := context.WithDeadline(context.Background(), deadline)
	defer stop()
	return recordContrast(ctx, dir, cases, func(ctx context.Context, name string, rows []shadow.Trial, l *privateLog) (int64, error) {
		if mode == "--guard-remaining" && name == "idle-1" {
			// Never reopen the interrupted scope or retry its deferred row.
			return 0, nil
		}
		if err := checkRuntime(ctx, endpoint); err != nil {
			return 0, err
		}
		fmt.Println("Contrast profile", name)
		return withWorkers(ctx, name, dir, true, func(pool []*worker) error {
			return measureProfile(ctx, name, pool, cases, rows, l)
		})
	})
}

type contrastProfile func(context.Context, string, []shadow.Trial, *privateLog) (int64, error)

func recordContrast(ctx context.Context, dir string, cases []shadow.Case, measure contrastProfile) error {
	tr := contrastPlan(cases)
	if err := os.Mkdir(dir, 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, "private.jsonl"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	log := &privateLog{f: f}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	host := &observedHost{Source: admission.SystemSource()}
	go watch(ctx, host, cancel)

	size := len(tr.Attempts) / len(cells)
	for i, name := range cells {
		if ctx.Err() != nil {
			break
		}
		tr.WallMS[name], err = measure(ctx, name, tr.Attempts[i*size:(i+1)*size], log)
		if err != nil {
			break
		}
	}
	host.mu.Lock()
	tr.MinAvailableBytes = host.low
	host.mu.Unlock()
	if ctx.Err() != nil {
		err = context.Cause(ctx)
	}
	// Preserve blocked and unattempted rows even on a stop. No retries.
	data, encErr := json.Marshal(tr)
	if encErr != nil {
		return encErr
	}
	if writeErr := os.WriteFile(filepath.Join(dir, "trace.json"), append(data, '\n'), 0600); writeErr != nil {
		return writeErr
	}
	return err
}
