package shadow

import (
	"fmt"
	"io"
)

// ceiling is an offline upper limit, not a deployable policy. Even a perfect
// choice avoids at most one fresh call on an eligible question. Allow it to
// avoid generation on all mandatory clarifications and refusals too, without
// charging for their delivery. No credit for exact repeats.
func ceiling(w io.Writer, s Study, tr Trace) {
	fmt.Fprintln(w, "\n### How cheap would verification have to be?\n\nPost-study sensitivity check. Imagine knowing the labels and resolving every eligible reuse, clarification and refusal for free. All other cases still require a fresh answer. This is a generous upper limit on avoidable generation work before indexing, errors and training. Compare it with the observed cost of checking all current requests. This calculation cannot choose an answer or a threshold.\n\n| Profile | Checks | At most avoidable units | Ceiling/check | Observed joint/check |\n|---|---|---|---|---|")
	for _, name := range []string{"idle-1", "idle-2", "loaded-1", "loaded-2"} {
		var n int64
		var saved, paid int64
		for k, a := range tr.Attempts {
			if a.Profile != name {
				continue
			}
			c, i := s.Audit[k%56/4], k%4
			if c.Targets[i].State != "current" {
				continue
			}
			if a.Fresh.Status != "complete" || a.Joint.Status != "complete" {
				n = 0
				break
			}
			n++
			l := s.Keys[c.ID]
			if l.Valid(c, i, 0) || l.Valid(c, i, 1) || l.Targets[i] == 'M' || l.Targets[i] == 'R' {
				saved += work(a.Fresh)
			}
			paid += work(a.Joint)
		}
		if n > 0 {
			fmt.Fprintf(w, "| %s | %d | %d | %.2f | %.2f |\n", name, n, saved, float64(saved)/float64(n), float64(paid)/float64(n))
		}
	}
}
