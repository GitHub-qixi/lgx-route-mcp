package routing

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
)

// The oracle takes one pass per priority, deliberately without an index.
func scan(n Network, query string) Matches {
	q := strings.ToLower(strings.TrimSpace(query))
	out := Matches{Network: n.ID, Places: []Place{}}
	for _, p := range n.Places {
		if q == p.ID {
			out.Places = append(out.Places, p)
			return out
		}
	}
	for _, partial := range []bool{false, true} {
		for _, p := range n.Places {
			for _, key := range append([]string{p.ID, p.Name}, p.Aliases...) {
				label := strings.ToLower(key)
				if (!partial && q != "" && label == q) || (partial && strings.Contains(label, q)) {
					out.Places = append(out.Places, p)
					break
				}
			}
		}
		if len(out.Places) > 0 {
			return out
		}
	}
	return out
}

func TestAllPlaceFragments(t *testing.T) {
	g := demo(t)
	terms := map[string]bool{"": true, "   ": true, "no such place": true}
	for _, p := range g.network.Places {
		for _, name := range append([]string{p.Name, p.ID}, p.Aliases...) {
			letters := []rune(name)
			for i := range letters {
				for j := i + 1; j <= len(letters); j++ {
					terms[string(letters[i:j])] = true
				}
			}
		}
	}
	for term := range terms {
		want := scan(g.network, term)
		for _, q := range []string{term, " " + strings.ToUpper(term) + " "} {
			if got := g.Search(q); !reflect.DeepEqual(got, want) {
				t.Fatalf("%q: got %+v, want %+v", q, got, want)
			}
		}
	}
}

func TestSearchRanking(t *testing.T) {
	const data = `{"id":"t","name":"Test","places":[
      {"id":"east","name":"South","aliases":["PARK","park","","Park East","West"]},
      {"id":"west","name":"Park","aliases":["park","SOUTH","park west"]},
      {"id":"south","name":"South Park","aliases":["park","south"]},
      {"id":"north","name":"Northern Park","aliases":["parkway"]}
    ]}`
	g, err := Load(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	for q, want := range map[string][]string{
		" West ": {"west"}, "SOUTH": {"south"}, "park": {"east", "west", "south"},
		"ark": {"east", "west", "south", "north"}, "": {"east", "west", "south", "north"},
		"no match": {},
	} {
		got := []string{}
		for _, p := range g.Search(q).Places {
			got = append(got, p.ID)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q: got %v, want %v", q, got, want)
		}
	}
}

func TestConcurrentSearchAndPlan(t *testing.T) {
	g := demo(t)
	before, err := g.JSON()
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 24 {
		wg.Go(func() {
			for range 20 {
				q := []string{"公园", "South Station", "park", "园", ""}[i%5]
				result := g.Search(q)
				if len(result.Places) == 0 {
					t.Errorf("no result for %q", q)
					return
				}
				result.Places[0].Name = "changed"
				result.Places[0].Aliases[0] = "changed"
				r, err := g.Plan(t.Context(), Request{From: "station", To: "museum", StepFree: i%2 == 0})
				if err != nil || !r.Found || (i%2 == 0 && r.Stairs != 0) {
					t.Errorf("route: %+v, %v", r, err)
					return
				}
			}
		})
	}
	wg.Wait()
	after, err := g.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("a caller changed shared data")
	}
}

func TestIndependentExactGroups(t *testing.T) {
	// A shared alias should grow a group without changing any of the
	// neighbouring ID entries that refer to the same backing array.
	const data = `{"id":"same","name":"Same","places":[
        {"id":"a","name":"A","aliases":["hall","one"]},
        {"id":"b","name":"B","aliases":["two"]},
        {"id":"c","name":"C","aliases":["hall","three"]},
        {"id":"d","name":"D","aliases":["hall","four","two"]}
    ]}`
	g, err := Load(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"hall", "one", "two", "three", "four", "a", "b", "c", "d"} {
		if !reflect.DeepEqual(g.Search(key), scan(g.network, key)) {
			t.Errorf("unexpected group for %s", key)
		}
	}
}

func testNetwork(b *testing.B, count int) []byte {
	b.Helper()
	if count == 16 {
		return example
	}
	n := Network{ID: "points", Name: "Points"}
	for i := range count {
		n.Places = append(n.Places, Place{
			ID:      fmt.Sprintf("p%05d", i),
			Name:    fmt.Sprintf("Stop %05d", i),
			Aliases: []string{fmt.Sprintf("Station %05d", i), fmt.Sprintf("站点 %05d", i)},
		})
	}
	data, err := json.Marshal(n)
	if err != nil {
		b.Fatal(err)
	}
	return data
}

func BenchmarkSearch(b *testing.B) {
	for _, size := range []int{16, 10000} {
		data := testNetwork(b, size)
		g, err := Load(bytes.NewReader(data))
		if err != nil {
			b.Fatal(err)
		}
		// Warm the per-graph index explicitly. LoadAndSearch below measures
		// one-shot use with a fresh graph on every iteration.
		g.Search("station")
		for _, t := range []struct{ label, small, large string }{
			{"ID", "station", "p09999"},
			{"Alias", "South Station", "Station 09999"},
			{"Fragment", "公园", "0999"},
			{"Miss", "No match", "No match"},
		} {
			q := t.small
			if size > 16 {
				q = t.large
			}
			b.Run(fmt.Sprintf("%d/%s", size, t.label), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					g.Search(q)
				}
			})
		}
		b.Run(fmt.Sprintf("%d/LoadAndSearch", size), func(b *testing.B) {
			query := "station"
			if size > 16 {
				query = "p09999"
			}
			b.ReportAllocs()
			for b.Loop() {
				fresh, err := Load(bytes.NewReader(data))
				if err != nil {
					b.Fatal(err)
				}
				fresh.Search(query)
			}
		})
		b.Run(fmt.Sprintf("%d/Load", size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := Load(bytes.NewReader(data)); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
