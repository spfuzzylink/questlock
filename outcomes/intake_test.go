package outcomes

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/spfuzzylink/questlock/client"
	"github.com/spfuzzylink/questlock/inference"
	"github.com/spfuzzylink/questlock/protocol"
)

func TestIntakeCountsOnlyStableSelectedRevisions(t *testing.T) {
	s, _, _ := testStore(t)
	since := record(t, s, task("fresh"), completed("fresh", 0)).CreatedAt
	record(t, s, task("edit"), deterministicRun("completed"))
	record(t, s, task("outside"), completed("outside", 0))
	reused := completed("reused", 0)
	a := &reused.Attempts[0]
	a.Reused, a.GenerationCalled, a.Usage, a.CostBasis = true, false, inference.Usage{}, "reuse_zero"
	record(t, s, task("reused"), reused)
	failed := completed("failed", 0)
	failed.Status, failed.Attempts[0].CheckPassed = "quality_failed", false
	record(t, s, task("failed"), failed)
	stopped := completed("stopped", 0)
	stopped.Status = "stopped" // Even a checked attempt cannot override a stop.
	record(t, s, task("stopped"), stopped)
	escalated := completed("escalated", 0)
	escalated.Attempts = append(failed.Attempts, escalated.Attempts...)
	record(t, s, task("escalated"), escalated)
	for _, id := range []string{"current", "prior", "repeat"} {
		record(t, s, task(id), completed("first", 0))
		if id != "repeat" {
			feedback(t, s, task(id), 1, accept("review", "first", number(1)))
		}
		if id != "current" {
			next := completed("second", 0)
			if id == "prior" {
				next.RequestDigest = digest("changed")
			}
			record(t, s, task(id), next)
		}
	}
	selected := []Task{task("edit"), task("fresh"), task("reused"), task("failed"), task("stopped"), task("escalated"), task("current"), task("prior"), task("repeat"), {ID: "fresh", Revision: "missing"}}
	got, err := s.Intake(ctx, selected, since)
	if err != nil {
		t.Fatal(err)
	}
	want := IntakeWindow{
		TaskCount: 9, Completed: 7, QualityFailed: 1, Stopped: 1,
		CurrentFeedback: 1, PriorFeedback: 1, RepeatedRuns: 2, RequestMismatches: 1,
		FreshUnreviewed: 2, EditedUnreviewed: 1, ReusedUnreviewed: 1,
	}
	if got.TaskCount != 10 || got.MissingReceipts != 1 || got.InWindow != want || !got.Since.Equal(since) || got.OutputAvailability != "unverified" {
		t.Fatalf("unexpected intake: %+v", got)
	}
	if x := snapshot(t, s, task("fresh")); x.Version != 1 || x.State.Status != "unreviewed" {
		t.Fatal("intake changed review state")
	}
}

func TestIntakeSeparatesOldRevisionsAndLateActivity(t *testing.T) {
	old := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	since := old.Add(time.Hour)
	selected := task("old")
	for _, tc := range []struct {
		name               string
		otherRun, feedback bool
	}{
		{"inactive", false, false},
		{"new run", true, false},
		{"new feedback", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := ledger{Schema: 1, Task: selected, CreatedAt: old, Runs: []RecordedRun{{Run: completed("old", 0), Version: 1, CreatedAt: old}}}
			if tc.otherRun {
				l.Runs = append(l.Runs, RecordedRun{Run: completed("late", 0), Version: 2, CreatedAt: since})
			}
			if tc.feedback {
				l.Events = []RecordedFeedback{{Feedback: accept("review", "old", number(1)), ExpectedVersion: 1, Version: 2, CreatedAt: since}}
			}
			content, err := json.Marshal(l)
			if err != nil {
				t.Fatal(err)
			}
			key, _ := Key(selected)
			b := &staticBroker{artifact: protocol.Artifact{Key: key, Content: string(content), Version: int64(len(l.Runs) + len(l.Events))}}
			got, err := (Store{Broker: b}).Intake(ctx, []Task{selected}, since)
			if err != nil || got.BeforeWindow+got.LateActivity != 1 || (got.LateActivity == 1) != (tc.otherRun || tc.feedback) || got.InWindow != (IntakeWindow{}) || b.publishCalls != 0 {
				t.Fatalf("unexpected intake: %+v, %v", got, err)
			}
		})
	}
}

type intakeBroker struct {
	staticBroker
	reads int
	next  protocol.Artifact
	err   error
}

func (b *intakeBroker) Get(context.Context, string) (protocol.Artifact, error) {
	b.reads++
	if b.reads == 1 {
		return b.artifact, nil
	}
	return b.next, b.err
}

func TestIntakeRechecksVersionsAndFailsClosed(t *testing.T) {
	selected := task("selected")
	since := time.Now().UTC().Add(-time.Hour)
	base := encodedLedger(t, selected, 1, 0)
	for _, tc := range []struct {
		name             string
		next             protocol.Artifact
		err              error
		invalid, changed int
	}{
		{"concurrent feedback", encodedLedger(t, selected, 1, 1), nil, 0, 1},
		{"mismatched task", encodedLedger(t, task("other"), 1, 0), nil, 1, 0},
		{"corrupt", protocol.Artifact{Key: base.Key, Version: 1, Content: "{}"}, nil, 1, 0},
		{"transport", protocol.Artifact{}, errors.New("private-transport"), 0, 0},
		{"denied", protocol.Artifact{}, &client.Error{Status: http.StatusForbidden, Code: "not_found", Message: "private-auth"}, 0, 0},
		{"wrong route", protocol.Artifact{}, &client.Error{Status: http.StatusNotFound, Code: "not_found", Message: "route not found"}, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := &intakeBroker{staticBroker: staticBroker{artifact: base}, next: tc.next, err: tc.err}
			got, err := (Store{Broker: b}).Intake(ctx, []Task{selected}, since)
			if b.publishCalls != 0 || b.reads != 2 || got.InWindow.TaskCount != 0 || got.ChangedDuringRead != tc.changed || got.InvalidOrMismatched != tc.invalid {
				t.Fatalf("unconfirmed task counted: %+v", got)
			}
			if (err != nil) != (tc.err != nil) || err != nil && (strings.Contains(err.Error(), "private") || got != (IntakeReport{})) {
				t.Fatalf("unsafe partial report: %+v %v", got, err)
			}
		})
	}
}

func TestIntakeRejectsInvalidInputsBeforeReading(t *testing.T) {
	b := &intakeBroker{}
	s := Store{Broker: b}
	since := time.Now().UTC()
	for _, tasks := range [][]Task{nil, {task("a"), {}}, {task("a"), task("a")}, make([]Task, MaxCohortTasks+1)} {
		if _, err := s.Intake(ctx, tasks, since); !errors.Is(err, ErrInvalid) {
			t.Fatal("invalid cohort accepted")
		}
	}
	for _, start := range []time.Time{{}, since.Add(time.Hour), since.In(time.FixedZone("east", 3600))} {
		if _, err := s.Intake(ctx, []Task{task("a")}, start); !errors.Is(err, ErrInvalid) {
			t.Fatal("invalid start accepted")
		}
	}
	if b.reads != 0 || b.publishCalls != 0 {
		t.Fatal("broker accessed for invalid input")
	}
}
