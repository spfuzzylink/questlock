package outcomes

import (
	"context"
	"math"
)

// ReviewedOutcome is the human portion of one arm in a field comparison.
// It carries no task or reviewer identity and makes no claim about correctness.
type ReviewedOutcome struct {
	Result  string `json:"result"`
	HumanMS int64  `json:"human_ms"`
}

// ReviewedOutcome reads a single dedicated task revision at the expected
// version. Bind the retained output to the final attempt of the reviewed run.
// Earlier work still counts. Never infer acceptance from a passed check.
func (s Store) ReviewedOutcome(ctx context.Context, task Task, expectedVersion int64, runID, outputSHA256 string) (ReviewedOutcome, error) {
	x, err := s.Get(ctx, task)
	if err != nil {
		return ReviewedOutcome{}, err
	}
	if x.Version != expectedVersion {
		return ReviewedOutcome{}, ErrConflict
	}
	if len(x.Events) == 0 || x.Events[len(x.Events)-1].Version != expectedVersion || x.Events[len(x.Events)-1].RunID != runID || (x.State.Status != "accepted" && x.State.Status != "rejected") {
		return ReviewedOutcome{}, invalid("a final review of this run is required")
	}
	last := x.Runs[len(x.Runs)-1]
	if last.ID != runID || outputSHA256 == "" || len(last.Attempts) == 0 || last.Attempts[len(last.Attempts)-1].OutputSHA256 != outputSHA256 {
		return ReviewedOutcome{}, invalid("reviewed output mismatch")
	}
	result := x.State.Status
	changed := x.State.FinalArtifactSHA256 != outputSHA256
	var minutes float64
	for _, e := range x.Events {
		if e.HumanMinutes == nil {
			return ReviewedOutcome{}, invalid("unknown human effort")
		}
		minutes += *e.HumanMinutes
		changed = changed || e.Kind == "rewritten" || e.RunID != runID || e.Kind == "rejected" || e.Kind == "accepted" && e.FinalArtifactSHA256 != outputSHA256
	}
	if minutes <= 0 || minutes*60000 > 1_000_000_000 {
		return ReviewedOutcome{}, invalid("review effort outside study limits")
	}
	if result == "accepted" && changed {
		result = "corrected"
	}
	return ReviewedOutcome{Result: result, HumanMS: int64(math.Ceil(minutes * 60000))}, nil
}
