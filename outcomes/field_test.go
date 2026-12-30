package outcomes

import (
	"errors"
	"testing"
)

func TestReadActualReview(t *testing.T) {
	s, _, _ := testStore(t)
	a := task("pilot")
	r := completed("fresh", 0)
	hash := r.Attempts[0].OutputSHA256
	read := func(version int64) (ReviewedOutcome, error) { return s.ReviewedOutcome(ctx, a, version, r.ID, hash) }
	record(t, s, a, r)
	if _, err := read(1); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	event := accept("first", r.ID, number(1))
	event.FinalArtifactSHA256 = hash
	feedback(t, s, a, 1, event)
	if v, err := read(2); err != nil || v != (ReviewedOutcome{"accepted", 60000}) {
		t.Fatal(v, err)
	}
	if _, err := s.ReviewedOutcome(ctx, a, 2, r.ID, digest("different")); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	feedback(t, s, a, 2, Feedback{ID: "edit", Kind: "rewritten", RunID: r.ID, Reason: "style", HumanMinutes: number(2)})
	if _, err := read(2); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if _, err := read(3); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	feedback(t, s, a, 3, accept("final", r.ID, number(.5)))
	if v, err := read(4); err != nil || v != (ReviewedOutcome{"corrected", 210000}) {
		t.Fatal(v, err)
	}
	feedback(t, s, a, 4, Feedback{ID: "reject", Kind: "rejected", RunID: r.ID, HumanMinutes: number(1)})
	if v, err := read(5); err != nil || v != (ReviewedOutcome{"rejected", 270000}) {
		t.Fatal(v, err)
	}
	feedback(t, s, a, 5, Feedback{ID: "open", Kind: "reopened", RunID: r.ID})
	if _, err := read(6); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	feedback(t, s, a, 6, accept("again", r.ID, number(1)))
	if _, err := read(7); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
}
