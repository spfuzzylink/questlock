package shadow

import (
	"bytes"
	"encoding/json"
	"math"
	"testing"
)

func TestFocusedStages(t *testing.T) {
	var buf bytes.Buffer
	if err := FocusedStages(&buf, "testdata/tide"); err != nil {
		t.Fatal(err)
	}
	t.Log(buf.String())
	var out struct {
		Status   string
		Profiles []stageProfile
	}
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil || out.Status != "blocked" || len(out.Profiles) != 4 {
		t.Fatal(err, out.Status)
	}
	for i, p := range out.Profiles {
		var us, in, out int64
		var ms float64
		var proposed int
		for name, n := range map[string]int{"first_paraphrase": 14, "later_paraphrase": 4, "changed": 34, "expired": 1, "revised": 1} {
			g := p.Targets[name]
			if g == nil || g.Requests != n || g.Fallbacks+g.Proposed != n {
				t.Fatalf("%s %+v", name, g)
			}
			us += g.TargetUS
			in += g.QwenInput
			out += g.QwenOutput
			ms += g.FallbackMS + g.AvoidedMS
			proposed += g.Proposed
		}
		if us != p.Reader.TargetUS || us+p.Reader.SourceUS+p.Reader.WaitUS+p.UnallocatedOverheadUS != p.CostUS ||
			math.Abs(ms-p.FreshMS) > 1e-6 || in != p.Input || out != p.Output || proposed != 6 ||
			p.ExactRepeat.P50P95MS != p.Exact || p.IncludingDevelopment[0].FirstProfitableN != []int64{156, 150, 153, 65}[i] {
			t.Fatalf("unmatched totals %+v", p)
		}
	}
}
