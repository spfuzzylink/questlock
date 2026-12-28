package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/spfuzzylink/questlock/admission"
)

func TestScheduleStopsBeforeLaterWork(t *testing.T) {
	cs, err := cases()
	if err != nil {
		t.Fatal(err)
	}
	e := planned(cs)
	var called []string
	fail := errors.New("unconfirmed")
	run := func(ctx context.Context, c example, r *row) error {
		called = append(called, r.Phase)
		r.Status = "complete"
		if r.Phase == "source" {
			r.Output = hash("wrong")
			return nil
		}
		return fail
	}
	if err := schedule(t.Context(), "idle-1", cs, e.Rows, []measureFunc{run}, testLog(t)); !errors.Is(err, fail) {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(called, []string{"source", "fresh"}) {
		t.Fatalf("retried or leaked work %v", called)
	}
	for i, r := range e.Rows {
		want := "unattempted"
		switch i {
		case 0:
			want = "complete"
		case 1, 2, 3:
			want = "withheld"
		case 4:
			want = "error"
		}
		if r.Status != want {
			t.Fatalf("%d: %+v", i, r)
		}
	}
}

func TestLoadedWorkersAndCancellation(t *testing.T) {
	cs, err := cases()
	if err != nil {
		t.Fatal(err)
	}
	e := planned(cs)
	rows := e.Rows[len(e.Rows)*3/4:]
	var calls atomic.Int32
	started := make(chan struct{})
	stop := errors.New("worker two failed")
	first := func(ctx context.Context, _ example, r *row) error {
		calls.Add(1)
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}
	second := func(ctx context.Context, _ example, r *row) error {
		calls.Add(1)
		<-started
		return stop
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if err := schedule(ctx, "loaded-2", cs, rows, []measureFunc{first, second}, testLog(t)); !errors.Is(err, stop) || calls.Load() != 2 {
		t.Fatalf("expected one batch, got %d calls: %v", calls.Load(), err)
	}
}

func TestWatchdogStopsOnCriticalOrUnavailableSignals(t *testing.T) {
	for _, known := range []bool{true, false} {
		ctx, cancel := context.WithCancelCause(t.Context())
		go watch(ctx, admission.SourceFunc(func(context.Context) (admission.Snapshot, error) {
			return admission.Snapshot{Known: known, MemoryPressure: admission.Critical}, nil
		}), cancel)
		select {
		case <-ctx.Done():
		case <-time.After(4 * time.Second):
			cancel(nil)
			t.Fatal("watchdog did not stop")
		}
	}
}

func TestRuntimePinAndNoRedirect(t *testing.T) {
	for _, bad := range []string{"version", "digest", "redirect"} {
		t.Run(bad, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/version":
					if bad == "version" {
						fmt.Fprint(w, `{"version":"0.1"}`)
						return
					}
					if bad == "redirect" {
						http.Redirect(w, r, "/do-not-follow", 307)
						return
					}
					fmt.Fprint(w, `{"version":"0.40.3"}`)
				case "/api/tags":
					fmt.Fprintf(w, `{"models":[{"name":%q,"digest":%q},{"name":%q,"digest":"other"}]}`, model, weights, embedModel)
				default:
					t.Error("redirect followed or inference attempted")
				}
			}))
			defer s.Close()
			if checkRuntime(t.Context(), s.URL) == nil {
				t.Fatal("accepted drift")
			}
		})
	}
}
