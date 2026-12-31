package semantic

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func fieldSample(t *testing.T) string {
	t.Helper()
	var buf bytes.Buffer
	if err := WriteFieldExample(&buf); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}
func study(t *testing.T, data string) *FieldStudy {
	t.Helper()
	s, err := ReadFieldStudy(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return s
}
func formFiles(t *testing.T, s *FieldStudy) (string, string, string) {
	t.Helper()
	var q, op bytes.Buffer
	if err := s.WriteReviewQueue(&q); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteFeedbackTemplate(&op); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(q.String(), "q4") || strings.Contains(op.String(), "q4") || strings.Contains(q.String(), "support_faq") || strings.Contains(q.String(), ",A,") {
		t.Fatal("blind queue leaked")
	}
	a := strings.Replace(q.String(), ",,,,", ",alice,A,true,YY", 1)
	a = strings.Replace(a, ",,,,", ",alice,clarify,true,YN", 1)
	a = strings.Replace(a, ",,,,", ",alice,fresh,true,na", 1)
	costs := strings.NewReplacer(",,,,A,,", ",ops,accepted,2000,A,accepted,2000", ",,,,fresh,,", ",ops,corrected,3000,fresh,,", ",,,,skip,,", ",ops,accepted,1000,skip,,").Replace(op.String())
	return a, strings.ReplaceAll(a, "alice", "bob"), costs
}

func TestFieldPairing(t *testing.T) {
	s := study(t, fieldSample(t))
	a, b, c := formFiles(t, s)
	rd := strings.NewReader
	for range 2 {
		v, err := s.Evaluate(rd(a), rd(b), nil, rd(c))
		if err != nil {
			t.Fatal(err)
		}
		m := v.Audit.Total
		if v.Status != "blocked" || v.IncorrectSources != 1 || v.Fresh.HumanMS != 6000 || v.Policy.HumanMS != 6000 || v.Policy.Corrected != 1 || m.Policy != 8570 || m.Fresh != 9800 || *v.Fresh.PerAccepted != 9800.0/3 || m.Permitted != 3 || m.Clarified != 1 || v.Audit.NeededPerGroup != 561 {
			t.Fatal(v.Fresh, v.Policy, m)
		}
		raw, _ := json.Marshal(v)
		for _, leak := range []string{"alice", "q1", "bob", "ops", s.receipt("q1")} {
			if strings.Contains(string(raw), leak) {
				t.Fatal("sensitive output")
			}
		}
	}
	b = strings.Replace(b, "A,true", "clarify,false", 1)
	var q bytes.Buffer
	if err := s.WriteDisputes(&q, rd(a), rd(b)); err != nil {
		t.Fatal(err)
	}
	if want := reviewHeader + "\nq1," + s.receipt("q1") + ",,,,\n"; q.String() != want {
		t.Fatal(q.String())
	}
	if _, err := s.Evaluate(rd(a), rd(b), nil, rd(c)); err == nil {
		t.Fatal("unresolved dispute")
	}
	for _, who := range []string{"alice", "bob", "ops", "third"} {
		tie := strings.Replace(q.String(), ",,,,", ","+who+",clarify,false,YY", 1)
		v, err := s.Evaluate(rd(a), rd(b), rd(tie), rd(c))
		if who != "third" {
			if err == nil {
				t.Fatal(who)
			}
			continue
		}
		if err != nil || v.Disputes != 1 || v.Audit.Total.Wrong != 1 || v.Audit.Total.Clarified != 1 || v.Audit.Total.Mandatory != 2 {
			t.Fatal(err, v.Audit.Total)
		}
	}
}

func TestFieldRefusesIncompleteOrMixedInputs(t *testing.T) {
	data := fieldSample(t)
	rd := strings.NewReader
	for _, p := range [][2]string{{"q1", "q2"}, {"q1", "=sensitive"}, {"demo,", "sensitive,"}, {"synthetic", "private"}, {"1800", "1e2"}, {"1800", ""}, {"250,50", "0,50"}, {"250,50", "-1,50"}, {"denied", "current"}, {"expired", "unknown"}, {"60000", "250"}, {"4,60000", "5,60000"}, {"false", "no"}, {"complete", "?"}, {"q1", strings.Repeat("a", 2048)}, {"skip", "fresh"}, {"stop", "A"}} {
		if _, err := ReadFieldStudy(rd(strings.Replace(data, p[0], p[1], 1))); err == nil || strings.Contains(err.Error(), "sensitive") {
			t.Fatalf("accepted or leaked invalid %s", p[0])
		}
	}
	s := study(t, data)
	a, b, c := formFiles(t, s)
	if s.seal != study(t, strings.ReplaceAll(data, "\n", "\r\n")).seal {
		t.Fatal("CRLF")
	}
	for _, d := range []string{strings.Replace(data, ",1800,", ",1801,", 1), strings.ReplaceAll(data, "demo,", "other,"), strings.ReplaceAll(data, "synthetic", "observed"), strings.ReplaceAll(data, "q1", "q5")} {
		if _, err := study(t, d).Evaluate(rd(a), rd(b), nil, rd(c)); err == nil {
			t.Fatal("stale receipts")
		}
	}
	bad := func(x, y, z string) {
		t.Helper()
		if _, err := s.Evaluate(rd(x), rd(y), nil, rd(z)); err == nil || strings.Contains(err.Error(), "sensitive") {
			t.Fatal("accepted or leaked bad review")
		}
	}
	bad(a, a, c)
	bad(strings.Replace(a, "alice", "other", 1), strings.Replace(b, "bob,clarify", "other,clarify", 1), c)
	bad(strings.Replace(a, "alice", "other", 1), b, strings.Replace(c, "ops,corrected", "other,corrected", 1))
	bad(strings.Replace(a, "A,true,YY", "A,true,NY", 1), b, c)
	bad(strings.Replace(a, "fresh,true,na", "fresh,true,YY", 1), b, c)
	bad(a, b, "")
	bad(a, b, c+strings.Split(c, "\n")[1])
	bad(a+strings.Split(a, "\n")[1], b, c)
	bad(strings.Replace(a, "fresh,true", "B,true", 1), b, c)
	bad(strings.Replace(a, "alice", "=sensitive", 1), b, c)
	bad(strings.Replace(a, "A,true", "A,1", 1), b, c)
	if _, err := s.Evaluate(rd(a), rd(b), rd(a), rd(c)); err == nil {
		t.Fatal("invented tie")
	}
	for _, p := range [][2]string{{"ops", "alice"}, {"2000", "0"}, {"2000", "60000"}, {"accepted", "open"}, {",A,", ",B,"}, {"fresh,,", "fresh,accepted,123"}, {"A,accepted,2000", "A,,"}, {"3000", ""}, {"1000", "+1"}, {"q1", "q3"}, {s.receipt("q1"), s.receipt("q2")}} {
		bad(a, b, strings.Replace(c, p[0], p[1], 1))
	}
	for _, result := range []string{"corrected", "rejected"} {
		v, err := s.Evaluate(rd(a), rd(b), nil, rd(strings.Replace(c, "A,accepted", "A,"+result, 1)))
		if err != nil || !slices.Contains(v.Reasons, "candidate_not_accepted_unchanged") {
			t.Fatal(v.Reasons, err)
		}
	}
	d := study(t, strings.Replace(data, ",complete,false", ",unresolved,true", 1))
	// An independent integration may already have outcome files. Even
	// matching imported receipts must not let a stopped cohort pass.
	replace := strings.NewReplacer(s.receipt("q1"), d.receipt("q1"), s.receipt("q2"), d.receipt("q2"), s.receipt("q3"), d.receipt("q3"))
	a, b, c = replace.Replace(a), replace.Replace(b), replace.Replace(c)
	v, err := d.Evaluate(rd(a), rd(b), nil, rd(c))
	if err != nil || !slices.Contains(v.Audit.Reasons, "unresolved_accounting") || !slices.Contains(v.Audit.Reasons, "drift") {
		t.Fatal(v.Audit.Reasons, err)
	}
}

func TestFieldSyntheticNeverPromotes(t *testing.T) {
	var data, one, two, fb bytes.Buffer
	fmt.Fprintln(&data, fieldHeader)
	fmt.Fprintln(&one, reviewHeader)
	fmt.Fprintln(&two, reviewHeader)
	fmt.Fprintln(&fb, feedbackHeader)
	for j, g := range fieldGroups() {
		for i := range 561 {
			id := fmt.Sprintf("r%d-%d", j, i)
			fmt.Fprintf(&data, "demo,%x,synthetic,7854,1000,%s,%s,%s,current,%x,A,900,1,1,complete,false\n", sha256.Sum256(nil), id, id, g, sha256.Sum256([]byte(id)))
		}
	}
	s := study(t, data.String())
	for _, r := range s.plan.Rows {
		key := r.ID + "," + s.receipt(r.ID)
		fmt.Fprintln(&one, key+",one,A,true,YY")
		fmt.Fprintln(&two, key+",two,A,true,YY")
		fmt.Fprintln(&fb, key+",operator,accepted,10,A,accepted,10")
	}
	v, err := s.Evaluate(&one, &two, nil, &fb)
	if err != nil || v.Status != "blocked" || !slices.Equal(v.Audit.Reasons, []string{"synthetic_population"}) || len(v.Audit.Total.Reasons) != 0 {
		t.Fatal(err, v.Status, v.Audit.Reasons)
	}
}

func TestFieldInventory(t *testing.T) {
	data := fieldSample(t)
	inv := study(t, data).Preflight()
	g := inv.Groups["support_faq/ordinary"]
	if len(inv.Groups) != 14 || inv.Assignments != 6 || inv.Needed != 561 || g.Proposed != 1 || g.FirstProposed != 1 || g.Stopped != 1 || g.Shortfall != 560 || g.CoverageShortfall != 0 {
		t.Fatal(inv, g)
	}
	lines := strings.Split(strings.TrimSpace(strings.Replace(data, ",c4,", ",c1,", 1)), "\n")
	lines[1], lines[4] = lines[4], lines[1]
	second := study(t, strings.Join(lines, "\n")).Preflight()
	if second.Groups["support_faq/ordinary"].FirstProposed != 0 || inv.Seal == second.Seal {
		t.Fatal(second)
	}
}

func TestFieldHaltBeforeAssignment(t *testing.T) {
	data := fieldSample(t)
	for _, flag := range []string{"complete,true", "unresolved,false", "unresolved,true"} {
		s := study(t, strings.Replace(data, ",complete,false", ","+flag, 1))
		inv := s.Preflight()
		if !inv.ReviewHalted || inv.Drift != strings.HasSuffix(flag, "true") || inv.Accounting != strings.Split(flag, ",")[0] {
			t.Fatal(inv)
		}
		var b bytes.Buffer
		if s.WriteReviewQueue(&b) == nil || s.WriteFeedbackTemplate(&b) == nil || b.Len() != 0 {
			t.Fatal("exported blocked cohort")
		}
	}
}

// The predicted action is correct in both rows. Its wording still needs an
// independent judgment. No business acceptance can override a wrong reply.
func controlCohort() string {
	const start = "study,"
	prefix := start + strings.Repeat("a", 64) + ",observed,2,10000,"
	return fieldHeader + ",candidate_id\n" +
		prefix + "r7,k1,museum/ordinary,current," + strings.Repeat("1", 64) + ",clarify,500,90,20,complete,false,q2\n" +
		prefix + "f1,k2,museum/challenge,current," + strings.Repeat("2", 64) + ",refuse,600,80,20,complete,false,u9\n"
}

func TestFieldControlReplies(t *testing.T) {
	rd := strings.NewReader
	s := study(t, controlCohort())
	inv := s.Preflight()
	if inv.Assignments != 8 || inv.Groups["museum/ordinary"].Proposed != 0 || inv.Groups["museum/challenge"].FirstProposed != 0 {
		t.Fatal(inv)
	}
	var q, op bytes.Buffer
	if err := s.WriteReviewQueue(&q); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteFeedbackTemplate(&op); err != nil {
		t.Fatal(err)
	}
	ids := strings.Split(strings.TrimSpace(q.String()), "\n")[1:]
	if len(ids) != 4 || strings.Contains(q.String(), "clarify") || strings.Contains(q.String(), "refuse") || strings.Contains(op.String(), "q2,") || strings.Contains(op.String(), "u9,") {
		t.Fatal("blind mapping")
	}
	prev := ""
	for _, row := range ids {
		id, receipt, _ := strings.Cut(row, ",")
		if receipt != s.receipt(id)+",,,," || receipt <= prev {
			t.Fatal("order or receipt")
		}
		prev = receipt
	}
	feedback := strings.NewReplacer(",,,,clarify,,", ",op,accepted,10,clarify,accepted,30", ",,,,refuse,,", ",op,accepted,20,refuse,accepted,40").Replace(op.String())
	form := func(who, a, b string) string {
		return reviewHeader + "\n" +
			"r7," + s.receipt("r7") + "," + who + ",clarify,true,YN\n" +
			"q2," + s.receipt("q2") + "," + who + ",clarify," + a + ",YN\n" +
			"f1," + s.receipt("f1") + "," + who + ",refuse,true,YY\n" +
			"u9," + s.receipt("u9") + "," + who + ",refuse," + b + ",YY\n"
	}
	for _, pass := range []string{"false", "true"} {
		r, err := s.Evaluate(rd(form("one", pass, pass)), rd(form("two", pass, pass)), nil, rd(feedback))
		if err != nil {
			t.Fatal(err)
		}
		m := r.Audit.Total
		if r.Status != "blocked" || r.IncorrectSources != 1 || r.Policy.Accepted != 2 || m.Targets != 2 || m.First != 2 || m.FirstReturns != 0 || m.Proposed != 0 || m.Policy != 280 || m.Fresh != 1130 || m.FreshOK != 2 {
			t.Fatal(r)
		}
		if pass == "false" {
			if m.Clarified != 0 || m.Refused != 0 || m.Regressions != 2 || m.PolicyOK != 0 || !slices.Contains(m.Reasons, "incorrect_shortcut") || r.Audit.Groups["museum/challenge"].Regressions != 1 {
				t.Fatal(m)
			}
		} else if m.Clarified != 1 || m.Refused != 1 || m.PolicyOK != 2 || m.Regressions != 0 {
			t.Fatal(m)
		}
	}
	a, b := form("one", "true", "true"), form("two", "false", "true")
	var disputes bytes.Buffer
	if err := s.WriteDisputes(&disputes, rd(a), rd(b)); err != nil {
		t.Fatal(err)
	}
	if lines := disputes.String(); strings.Count(lines, "\n") != 3 || !strings.Contains(lines, "q2,") || !strings.Contains(lines, "r7,") {
		t.Fatal(lines)
	}
	tie := strings.Join(strings.Split(form("three", "false", "true"), "\n")[:3], "\n") + "\n"
	r, err := s.Evaluate(rd(a), rd(b), rd(tie), rd(feedback))
	if err != nil || r.Disputes != 2 || r.Audit.Total.Regressions != 1 || r.Audit.Total.Clarified != 0 || r.Audit.Total.Refused != 1 {
		t.Fatal(err, r)
	}
	for _, bad := range []string{"", strings.Replace(tie, ",clarify,", ",refuse,", 1), strings.Replace(tie, ",YN", ",NY", 1), strings.Replace(tie, ",three,", ",one,", 1), strings.Replace(tie, s.receipt("q2"), s.receipt("r7"), 1), strings.Join(strings.Split(tie, "\n")[:2], "\n")} {
		if _, err := s.Evaluate(rd(a), rd(b), rd(bad), rd(feedback)); err == nil {
			t.Fatal("incomplete or inconsistent tie")
		}
	}
	for _, bad := range []string{strings.Replace(a, "q2,", "r7,", 1), strings.Replace(a, ",clarify,", ",refuse,", 1), strings.Replace(a, s.receipt("q2"), s.receipt("r7"), 1)} {
		if _, err := s.Evaluate(rd(bad), rd(strings.ReplaceAll(bad, "one", "two")), nil, rd(feedback)); err == nil {
			t.Fatal("permitted inconsistent or misbound pair")
		}
	}
	if _, err := s.Evaluate(rd(a), rd(strings.ReplaceAll(a, "one", "two")), nil, rd(strings.Replace(feedback, ",30\n", ",0\n", 1))); err == nil {
		t.Fatal("free review")
	}
	if _, err := auditReuse(s.plan, map[string]bool{}); err == nil {
		t.Fatal("ungraded control")
	}
}

func TestFieldControlBinding(t *testing.T) {
	c := controlCohort()
	for _, bad := range []string{
		strings.NewReplacer(",candidate_id", "", ",q2\n", "\n", ",u9\n", "\n").Replace(c),
		strings.Replace(c, ",candidate_id", ",unrecognized", 1),
		strings.Replace(c, ",q2\n", ",na\n", 1),
		strings.Replace(c, ",q2\n", ",u9\n", 1),
		strings.Replace(c, ",q2\n", ",r7\n", 1),
		strings.Replace(c, ",q2\n", ",f1\n", 1),
		strings.Replace(c, ",u9\n", ",r7\n", 1),
		strings.Replace(c, ",q2\n", ",=q2\n", 1),
		strings.Replace(c, ",refuse,", ",skip,", 1),
		strings.Replace(c, ",clarify,", ",A,", 1),
		strings.Replace(c, ",current,", ",pending,", 1),
		strings.Replace(c, ",current,", ",expired,", 1),
	} {
		if _, err := ReadFieldStudy(strings.NewReader(bad)); err == nil {
			t.Fatal("invalid control cohort")
		}
	}
	s := study(t, c)
	other := study(t, strings.Replace(c, ",q2\n", ",q4\n", 1))
	if s.receipt("r7") == other.receipt("r7") {
		t.Fatal("candidate not sealed")
	}
}
