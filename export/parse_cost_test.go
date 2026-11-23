package export

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Hosts import text from callers they don't trust (model_import), so a
// parse must cost about linear time in its input. Both cases below took
// seconds to minutes at well under the 1 MB request limit when each repeated
// id scanned its earlier copies and each relationship scanned every node.

func TestRepeatedEdgeIsLinear(t *testing.T) {
	src := "flowchart LR\n" + strings.Repeat("a-->b\n", 20000)
	start := time.Now()
	m, err := ParseMermaid(src)
	if err != nil {
		t.Fatal(err)
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Fatalf("20000 repeated edges took %v", took)
	}
	// Ids are unchanged: the first free suffix, in order.
	if len(m.Edges) != 20000 || m.Edges[0].ID != "a--b" || m.Edges[1].ID != "a--b-2" || m.Edges[19999].ID != "a--b-20000" {
		t.Fatalf("edge ids: %s, %s, %s", m.Edges[0].ID, m.Edges[1].ID, m.Edges[len(m.Edges)-1].ID)
	}
}

func TestUniqueSkipsClaimedSuffixes(t *testing.T) {
	x := newIDs()
	x.claim("a-3")
	got := []string{x.fresh("a"), x.fresh("a"), x.fresh("a"), x.fresh("a")}
	if strings.Join(got, ",") != "a,a-2,a-4,a-5" {
		t.Fatalf("fresh ids: %v", got)
	}
}

func TestOutlineRelationshipsAreLinear(t *testing.T) {
	var b strings.Builder
	b.WriteString("# T\n\nS\n\n")
	const n = 20000
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "- L%d `i%d`\n", i, i)
	}
	b.WriteString("\n## Relationships\n\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "- l%d -> `i%d`: r\n", n-1, n-2)
	}
	start := time.Now()
	m, err := ParseOutline(b.String())
	if err != nil {
		t.Fatal(err)
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Fatalf("%d relationships over %d areas took %v", n, n, took)
	}
	if e := m.Edges[0]; e.From != fmt.Sprintf("i%d", n-1) || e.To != fmt.Sprintf("i%d", n-2) {
		t.Fatalf("edge resolved to %s -> %s", e.From, e.To)
	}
}

func TestFoldKeyMatchesEqualFold(t *testing.T) {
	words := []string{"", "a", "A", "k", "K", "K", "s", "S", "ſ", "ß", "ẞ", "Σ", "σ", "ς", "Straße", "STRASSE", "\xff", "�", "Ǆ", "ǅ", "ǆ", "İ", "i", "ı"}
	for _, a := range words {
		for _, b := range words {
			if (foldKey(a) == foldKey(b)) != strings.EqualFold(a, b) {
				t.Errorf("%q vs %q: foldKey %v, EqualFold %v", a, b, foldKey(a) == foldKey(b), strings.EqualFold(a, b))
			}
		}
	}
}
