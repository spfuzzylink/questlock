package shadow

import (
	"math"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestRidgeFit(t *testing.T) {
	cs, err := ContrastDevelopment()
	if err != nil {
		t.Fatal(err)
	}
	keys, err := developmentLabels()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("testdata/contrast-dev.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := readContrast(data, cs, 1)
	if err != nil {
		t.Fatal(err)
	}
	// Independent NumPy Newton solution on the frozen development pairs.
	for _, test := range []struct {
		omit string
		want []float64
	}{
		{"", []float64{-2.6403897819482935, -0.20755114048005807, -3.364215398733216, 0.8107698127166195, -3.2233192031551736, -4.7706435644286}},
		{"train", []float64{-3.0413139825630213, -0.01889616070403255, -3.117243755867951, 0.5900254498930766, -3.457973821417469, -4.734707120576668}},
	} {
		w, err := fitRidge(cs, rows, keys, test.omit)
		if err != nil || len(w) != 71 {
			t.Fatal(err, len(w))
		}
		count, good := 0, 0
		for k, c := range cs {
			for i, target := range c.Targets {
				if target.State != "current" {
					continue
				}
				for j, source := range rows[k].Result.Sources {
					if keys[c.ID].Valid(c, i, j) {
						good++
					}
					if at := slices.Index([]int{0, 1, 187, 275, 450, 783}, count); at >= 0 {
						row := rows[k].Result.Targets[i]
						got := w.logit(c, i, j, source[1], row[0], row[1+2*j], source[0], row[2+2*j])
						if !(math.Abs(got-test.want[at]) < 1e-9) {
							t.Errorf("omit %q pair %d got %.12f want %.12f", test.omit, count, got, test.want[at])
						}
					}
					count++
				}
			}
		}
		if count != 784 || good != 204 {
			t.Fatal(count, good)
		}
		if test.omit != "" {
			for k, c := range cs {
				if strings.HasPrefix(c.ID, test.omit) {
					delete(keys, c.ID)
				}
				for _, src := range rows[k].Result.Sources {
					src[2].Score = 123
				}
				cs[k].Family = "unused"
			}
			again, err := fitRidge(cs, rows, keys, test.omit)
			if err != nil || !slices.Equal(w, again) {
				t.Fatal("held-out labels or unused read influenced the fit", err)
			}
			if _, err := fitRidge(cs, rows, keys, ""); err == nil {
				t.Fatal("accepted missing training labels")
			}
		}
	}
}
