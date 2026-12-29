package main

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/spfuzzylink/questlock/admission"
	"github.com/spfuzzylink/questlock/client"
	"github.com/spfuzzylink/questlock/delegation"
	"github.com/spfuzzylink/questlock/inference"
	"github.com/spfuzzylink/questlock/internal/httpapi"
	"github.com/spfuzzylink/questlock/internal/store"
)

type evidence struct {
	Workload string           `json:"workload_sha256"`
	Wall     map[string]int64 `json:"wall_ms"`
	Rows     []row            `json:"rows"`
}

func planned(cs []example) evidence {
	e := evidence{Workload: workloadHash, Wall: map[string]int64{}}
	if len(cs) > 0 && cs[0].record != nil {
		e.Workload = selectorHash
	}
	if len(cs) > 0 && cs[0].body() {
		e.Workload = bodyHash
	}
	if len(cs) > 0 && cs[0].topic != nil {
		e.Workload = intentHash
		if cs[0].layoutTrial {
			e.Workload = layoutHash
			if cs[0].boundTrial {
				e.Workload = boundHash
			}
		}
	}
	phases := phasesFor(cs)
	for _, cell := range cells {
		for i, c := range cs {
			for _, phase := range phases {
				e.Rows = append(e.Rows, row{Cell: cell, Case: c.id(), Phase: phase, Worker: 1 + i%workers(cell), Status: "unattempted"})
			}
		}
	}
	return e
}

func workers(cell string) int {
	if strings.HasSuffix(cell, "-2") {
		return 2
	}
	return 1
}

type journal struct {
	mu   sync.Mutex
	file *os.File
}

func (j *journal) write(r row) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := json.NewEncoder(j.file).Encode(r); err != nil {
		return err
	}
	return j.file.Sync()
}

type measureFunc func(context.Context, example, *row) error

func runCase(ctx context.Context, c example, rows []row, measure measureFunc, j *journal) error {
	var sourceOK bool
	var prior row
	for i := range rows {
		if err := ctx.Err(); err != nil {
			return err
		}
		r := &rows[i]
		if !sourceOK && dependentPhase(r.Phase) {
			r.Status, r.Reason = "withheld", "source_failed"
			if err := j.write(*r); err != nil {
				return err
			}
			continue
		}
		r.Status = "started"
		if err := j.write(*r); err != nil {
			return err
		}
		err := measure(ctx, c, r)
		switch r.Phase {
		case "source":
			sourceOK = r.correct(c)
		case "positive", "fresh":
			prior = *r
		case "exact", "fresh_exact":
			if err == nil && (r.Job != prior.Job || r.Output != prior.Output) {
				err = errors.New("exact identity mismatch")
			}
		}
		if err != nil {
			r.Status = "error"
			if r.Reason == "" {
				r.Reason = "unconfirmed"
			}
		}
		if writeErr := j.write(*r); writeErr != nil {
			return writeErr
		}
		if err != nil {
			return fmt.Errorf("%s/%s/%s: %w", r.Cell, r.Case, r.Phase, err)
		}
	}
	return nil
}

// A batch has at most two offers. A single worker drains them in order.
// With two workers each owns one stream, its own router and its own token.
// No worker can borrow the other's capacity or take over a failed claim.
func schedule(ctx context.Context, cell string, cs []example, rows []row, pool []measureFunc, j *journal) error {
	phases := phasesFor(cs)
	width := 1
	if strings.HasPrefix(cell, "loaded-") {
		width = 2
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	for base := 0; base < len(cs); base += width {
		submitted := time.Now()
		var group sync.WaitGroup
		for k := range pool {
			group.Go(func() {
				for i := base; i < min(base+width, len(cs)); i++ {
					if i%len(pool) != k || ctx.Err() != nil {
						continue
					}
					batch := rows[i*len(phases) : (i+1)*len(phases)]
					batch[0].QueueMS = time.Since(submitted).Milliseconds()
					if err := runCase(ctx, cs[i], batch, pool[k], j); err != nil {
						cancel(err)
						return
					}
				}
			})
		}
		group.Wait()
		if ctx.Err() != nil {
			return context.Cause(ctx)
		}
	}
	return nil
}

func watch(ctx context.Context, source admission.Source, cancel context.CancelCauseFunc) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// A suspended host can pause the monotonic clock.
			if deadline, ok := ctx.Deadline(); ok && !time.Now().UTC().Before(deadline) {
				cancel(context.DeadlineExceeded)
				return
			}
			s, err := source.Sample(ctx)
			if err != nil || !s.Known || s.MemoryPressure == admission.Critical {
				cancel(errors.New("capacity watchdog stopped the run"))
				return
			}
		}
	}
}

func runCell(ctx context.Context, cell string, cs []example, rows []row, j *journal, dir string) (int64, error) {
	return withWorkers(ctx, cell, dir, len(cs) > 0 && cs[0].topic != nil, func(ws []*worker) error {
		var pool []measureFunc
		for _, w := range ws {
			pool = append(pool, w.measure)
		}
		return schedule(ctx, cell, cs, rows, pool, j)
	})
}

func withWorkers(ctx context.Context, cell, dir string, extended bool, run func([]*worker) error) (int64, error) {
	db, err := store.Open(filepath.Join(dir, cell+".db"))
	if err != nil {
		return 0, err
	}
	defer db.Close()
	server := httptest.NewTLSServer(httpapi.New(db))
	defer server.Close()
	ca := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	var pool []*worker
	for i := range workers(cell) {
		token, err := db.CreateToken(ctx, fmt.Sprintf("worker-%d", i+1), cell)
		if err != nil {
			return 0, err
		}
		b, err := client.NewWithTLSRoots(server.URL, token, ca)
		if err != nil {
			return 0, err
		}
		p, err := inference.NewOllamaProviderContext(ctx, endpoint, model)
		if err != nil {
			return 0, err
		}
		defer p.Close()
		if p.ModelDigest() != weights {
			return 0, errors.New("weights mismatch")
		}
		w, err := newWorker(b, p, endpoint, admission.SystemSource())
		if err != nil {
			return 0, err
		}
		if extended {
			bounded := policy
			bounded.MaxWaitMS = 180000
			w.gate, err = delegation.NewResourceAdmission(bounded, admission.SystemSource())
			if err != nil {
				return 0, err
			}
		}
		pool = append(pool, w)
	}
	start := time.Now()
	err = run(pool)
	return time.Since(start).Milliseconds(), err
}

func live(dir string, cs []example) error {
	if !filepath.IsAbs(dir) {
		return errors.New("use a new absolute private directory")
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		return err
	}
	j, err := os.OpenFile(filepath.Join(dir, "journal.jsonl"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer j.Close()
	log := &journal{file: j}
	e := planned(cs)
	now := time.Now().UTC()
	midnight := now.Truncate(24 * time.Hour).Add(24 * time.Hour)
	deadline := minTime(now.Add(2*time.Hour), midnight.Add(-time.Minute))
	if len(cs) > 0 && cs[0].layoutTrial {
		deadline = minTime(deadline, time.Date(2026, 12, 29, 11, 27, 0, 0, time.UTC))
		if !now.Before(deadline) {
			return errors.New("layout trial window closed")
		}
	}
	ctx, stop := context.WithDeadline(context.Background(), deadline)
	defer stop()
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	go watch(ctx, admission.SystemSource(), cancel)
	size := len(cs) * len(phasesFor(cs))
	for i, cell := range cells {
		if ctx.Err() != nil {
			err = context.Cause(ctx)
			break
		}
		e.Wall[cell], err = runCell(ctx, cell, cs, e.Rows[i*size:(i+1)*size], log, dir)
		if ctx.Err() != nil {
			err = context.Cause(ctx)
		}
		if err != nil {
			break
		}
	}
	data, encErr := json.Marshal(e)
	if encErr != nil {
		return encErr
	}
	if writeErr := os.WriteFile(filepath.Join(dir, "observations.json"), append(data, '\n'), 0600); writeErr != nil {
		return writeErr
	}
	return err
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
