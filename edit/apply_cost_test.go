package edit

import (
	"testing"
	"time"

	"github.com/craggy-io/modelling-services/model"
)

// TestLongOpListIsLinear: a host applies op lists from callers it doesn't
// trust. Twenty thousand moves (about a megabyte of JSON) took seconds when
// each op's inverse was prepended; the inverse must still undo them all.
func TestLongOpListIsLinear(t *testing.T) {
	m := model.New("x", "long op list")
	m.Nodes = []model.Node{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}
	ops := make([]Op, 20000)
	for i := range ops {
		ops[i] = Op{Op: NodeMove, ID: "a", Index: At(i % 2)}
	}
	start := time.Now()
	next, inverse, err := Apply(m, ops, model.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Fatalf("20000 ops took %v", took)
	}
	back, _, err := Apply(next, inverse, model.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if back.Nodes[0].ID != "a" || back.Nodes[1].ID != "b" || len(inverse) != len(ops) {
		t.Fatalf("inverse did not restore the model: %v", back.Nodes)
	}
}
