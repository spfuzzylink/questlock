package outcomes

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/spfuzzylink/questlock/client"
)

// IntakeReport counts explicit task revisions only. Each contributes once to
// missing, invalid, changed, before-window, late activity or the in-window total.
type IntakeReport struct {
	TaskCount           int          `json:"task_count"`
	Since               time.Time    `json:"since"`
	ObservedAt          time.Time    `json:"observed_at"`
	Coverage            string       `json:"coverage"`
	OutputAvailability  string       `json:"output_availability"`
	MissingReceipts     int          `json:"missing_receipts"`
	InvalidOrMismatched int          `json:"invalid_or_mismatched"`
	ChangedDuringRead   int          `json:"changed_during_read"`
	BeforeWindow        int          `json:"before_window"`
	LateActivity        int          `json:"late_activity"`
	InWindow            IntakeWindow `json:"in_window"`
}

// IntakeWindow counts only stable revisions first recorded in the window.
// Latest execution, feedback and repetition are independent observations.
// Fresh generation, edit and reuse counts require exactly one completed run and no feedback.
type IntakeWindow struct {
	TaskCount         int `json:"task_count"`
	Completed         int `json:"completed"`
	QualityFailed     int `json:"quality_failed"`
	Stopped           int `json:"stopped"`
	CurrentFeedback   int `json:"current_feedback"`
	PriorFeedback     int `json:"prior_feedback"`
	RepeatedRuns      int `json:"repeated_runs"`
	RequestMismatches int `json:"request_mismatches"`
	FreshUnreviewed   int `json:"fresh_unreviewed"`
	EditedUnreviewed  int `json:"edited_unreviewed"`
	ReusedUnreviewed  int `json:"reused_unreviewed"`
}

// Intake reads selected outcome ledgers up to twice to check versions.
// Each observed revision may change after its second read. Broker failures
// abort the report. Only explicit feedback can establish human acceptance.
func (s Store) Intake(ctx context.Context, tasks []Task, since time.Time) (IntakeReport, error) {
	now := time.Now().UTC()
	if s.Broker == nil || !validTime(since) || since.After(now) || len(tasks) == 0 || len(tasks) > MaxCohortTasks {
		return IntakeReport{}, invalid("intake requires a broker, a UTC start no later than now and 1 to 256 explicit tasks")
	}
	versions := make(map[Task]int64, len(tasks))
	for _, task := range tasks {
		if err := validateTask(task); err != nil {
			return IntakeReport{}, err
		}
		if _, exists := versions[task]; exists {
			return IntakeReport{}, invalid("cohort contains a duplicate task revision")
		}
		versions[task] = 0
	}
	report := IntakeReport{
		TaskCount: len(tasks), Since: since.UTC(), ObservedAt: now,
		Coverage:           "explicit_cohort_outcome_metadata_only",
		OutputAvailability: "unverified",
	}
	for _, task := range tasks {
		snapshot, err := s.intakeSnapshot(ctx, task)
		if errors.Is(err, ErrInvalid) {
			report.InvalidOrMismatched++
			delete(versions, task)
			continue
		}
		if err != nil {
			return IntakeReport{}, err
		}
		versions[task] = snapshot.Version
	}
	for _, task := range tasks {
		version, ok := versions[task]
		if !ok {
			continue
		}
		snapshot, err := s.intakeSnapshot(ctx, task)
		switch {
		case errors.Is(err, ErrInvalid):
			report.InvalidOrMismatched++
		case err != nil:
			return IntakeReport{}, err
		case snapshot.Version != version:
			report.ChangedDuringRead++
		case version == 0:
			report.MissingReceipts++
		default:
			report.observe(snapshot)
		}
	}
	return report, nil
}

func (s Store) intakeSnapshot(ctx context.Context, task Task) (Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return Snapshot{}, err
	}
	x, err := s.Get(ctx, task)
	if err == nil || errors.Is(err, ErrInvalid) {
		return x, err
	}
	// Version zero represents confirmed absence. The HTTP router also uses
	// not_found for a bad endpoint, which cannot establish absence.
	var service *client.Error
	if errors.As(err, &service) && service.Status == http.StatusNotFound && service.Code == "not_found" && service.Message == "artifact not found" {
		return Snapshot{}, nil
	}
	if ctx.Err() != nil {
		return Snapshot{}, ctx.Err()
	}
	// Never echo a transport URL, task key or untrusted broker message.
	return Snapshot{}, errors.New("could not read outcome metadata from the authenticated broker")
}

func (r *IntakeReport) observe(x Snapshot) {
	// Concurrent writers can record timestamps out of commit order.
	first, last := x.CreatedAt, x.CreatedAt
	include := func(t time.Time) {
		if t.Before(first) {
			first = t
		}
		if t.After(last) {
			last = t
		}
	}
	for _, run := range x.Runs {
		include(run.CreatedAt)
	}
	for _, event := range x.Events {
		include(event.CreatedAt)
	}
	switch {
	case !x.CreatedAt.Equal(x.Runs[0].CreatedAt) || last.After(r.ObservedAt):
		r.InvalidOrMismatched++
	case last.Before(r.Since):
		r.BeforeWindow++
	case first.Before(r.Since):
		r.LateActivity++
	default:
		r.InWindow.observe(x)
	}
}

func (w *IntakeWindow) observe(x Snapshot) {
	w.TaskCount++
	last := x.Runs[len(x.Runs)-1]
	switch last.Status {
	case "quality_failed":
		w.QualityFailed++
	case "stopped":
		w.Stopped++
	case "completed":
		w.Completed++
	}
	if len(x.Events) > 0 {
		if x.Events[len(x.Events)-1].RunID == last.ID {
			w.CurrentFeedback++
		} else {
			w.PriorFeedback++
		}
	}
	if len(x.Runs) > 1 {
		w.RepeatedRuns++
		for _, run := range x.Runs {
			if run.RequestDigest != last.RequestDigest {
				w.RequestMismatches++
				break
			}
		}
		return
	}
	if last.Status == "completed" && len(x.Events) == 0 {
		// Store.Get validates the completed run's final checked target attempt.
		a := last.Attempts[len(last.Attempts)-1]
		switch {
		case a.Reused:
			w.ReusedUnreviewed++
		case a.CostBasis == "deterministic_edit":
			w.EditedUnreviewed++
		default:
			w.FreshUnreviewed++
		}
	}
}
