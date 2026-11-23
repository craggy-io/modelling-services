package query

import (
	"fmt"
	"testing"
	"time"

	"github.com/craggy-io/modelling-services/model"
)

// TestPathsIsBounded: a chain of parallel edges has 2^n simple paths. Paths
// to a node they never reach, with a long maxLen, must still end quickly
// (MaxPathSteps), because a host answers Paths for any caller.
func TestPathsIsBounded(t *testing.T) {
	m := model.New("chain", "parallel edges")
	const n = 60
	for i := 0; i < n; i++ {
		m.Nodes = append(m.Nodes, model.Node{ID: fmt.Sprintf("n%d", i), Label: "n"})
	}
	m.Nodes = append(m.Nodes, model.Node{ID: "unreached", Label: "u"})
	for i := 0; i+1 < n; i++ {
		for k := 0; k < 2; k++ {
			m.Edges = append(m.Edges, model.Edge{ID: fmt.Sprintf("e%d-%d", i, k), From: fmt.Sprintf("n%d", i), To: fmt.Sprintf("n%d", i+1), Label: "to"})
		}
	}
	if err := m.Validate(model.Limits{}); err != nil {
		t.Fatal(err)
	}
	ix := model.NewIndex(m)
	done := make(chan [][]string, 1)
	go func() { done <- Paths(ix, "n0", "unreached", 1000, 1) }()
	select {
	case got := <-done:
		if len(got) != 0 {
			t.Fatalf("paths to an unreached node: %v", got)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Paths still walking after 10s: unbounded")
	}
	// Reaching the end: as many paths as asked for, yet bounded in total work.
	got := Paths(ix, "n0", fmt.Sprintf("n%d", n-1), 1000, 1<<30)
	if len(got) == 0 {
		t.Fatal("no paths along the chain")
	}
	total := 0
	for _, p := range got {
		total += len(p)
	}
	if total > 2*MaxPathSteps {
		t.Fatalf("returned %d edge ids, over the step budget", total)
	}
}
