package passage

import (
	"github.com/spfuzzylink/questlock/inference"
	"github.com/spfuzzylink/questlock/questions"
	"reflect"
	"testing"
)

func TestTopicRequest(t *testing.T) {
	d := questions.Definition{Topic: "induction", Terms: []string{"induction"}, Concepts: []questions.Concept{{Name: "host", Aliases: []string{"presenter"}}, {Name: "guest"}, {Name: "visitor"}}}
	topic, err := questions.Compile(d)
	if err != nil {
		t.Fatal(err)
	}
	r, err := FromBodies([]string{"Host: speak.", "Guest: listen.", "Visitor: observe."})
	if err != nil {
		t.Fatal(err)
	}
	budget := inference.TokenBudget{InputTokens: 131072, OutputTokens: 8192, TotalTokens: 139264}
	a, _, err := r.TopicRequest(topic, "guide", "What is my induction as a presenter?", "local", budget)
	b, _, err2 := r.TopicRequest(topic, "guide", "Host instructions", "local", budget)
	if err != nil || err2 != nil || !reflect.DeepEqual(a, b) || a.Spec.Input == "" || a.SemanticReuse != nil || a.Policy.Local.Spec.ReuseForSeconds != 3600 {
		t.Fatalf("canonical request: %v %v", err, err2)
	}
	c, _, err := r.TopicRequest(topic, "guide", "Guest instructions", "local", budget)
	if err != nil || c.Spec.Input == a.Spec.Input {
		t.Fatal("role collision")
	}
	for _, q := range []string{"guest or host", "induction information", "attendee", "host after close"} {
		empty, decision, err := r.TopicRequest(topic, "guide", q, "local", budget)
		if err != nil || decision.Status == "matched" || empty.Spec.Task != "" {
			t.Fatalf("unexpected request for %q", q)
		}
	}
	d.Terms = append(d.Terms, "welcome")
	changed, _ := questions.Compile(d)
	alt, _ := FromBodies([]string{"Host: speak.", "Guest: listen.", "Visitor: sit."})
	for _, version := range []struct {
		r *Record
		t *questions.Topic
	}{{alt, topic}, {r, changed}} {
		next, _, err := version.r.TopicRequest(version.t, "guide", "Host instructions", "local", budget)
		if err != nil || next.Spec.Revision == a.Spec.Revision {
			t.Fatal("stale revision")
		}
	}
}
