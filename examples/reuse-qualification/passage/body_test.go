package passage

import (
	"strings"
	"testing"
)

func TestBodyChoices(t *testing.T) {
	texts := []string{"First.", "Second.\nNext.", "Third."}
	r, err := FromBodies(texts)
	if err != nil {
		t.Fatal(err)
	}
	for choice, want := range map[string]string{"A": texts[0], "B": texts[1], " C\n": texts[2], "X": Abstention, "C.": InvalidChoice, "": InvalidChoice, "a": InvalidChoice} {
		if got := r.Render(choice); got != want || r.Supports(got) != (want != Abstention && want != InvalidChoice) {
			t.Errorf("%q gave %q", choice, got)
		}
	}
	texts[2] = "New."
	newRecord, err := FromBodies(texts)
	if err != nil || r.Render("C") != "Third." || r.Supports("New.") || newRecord.Revision() == r.Revision() {
		t.Fatal("body not bound to snapshot")
	}
	for _, bad := range [][]string{nil, {"a", "b"}, {"a", "b", "A"}, {"a", "b", InvalidChoice}, {"a", "b", Abstention}, {"a", "b", " c"}, {"a", "b", "\xff"}, {"a", "b", strings.Repeat("c", 16383)}} {
		if _, err := FromBodies(bad); err == nil {
			t.Error("invalid input accepted")
		}
	}
}
