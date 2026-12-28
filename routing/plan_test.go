package routing

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
)

func demo(t testing.TB) *Graph {
	t.Helper()
	graph, err := Demo()
	if err != nil {
		t.Fatal(err)
	}
	return graph
}

func TestPlan(t *testing.T) {
	g := demo(t)
	for _, tc := range []struct {
		name          string
		request       Request
		meters, steps int
		found         bool
	}{
		{"short", Request{From: "station", To: "museum"}, 1140, 36, true},
		{"avoid", Request{From: "station", To: "museum", StepFree: true}, 1440, 0, true},
		{"cut", Request{From: "station", To: "museum", Closed: []string{"stone-bridge", "sun-bridge", "willow-bridge"}}, 0, 0, false},
		{"no fallback", Request{From: "station", To: "deck", StepFree: true}, 0, 0, false},
		{"no partial", Request{From: "station", To: "deck", Via: "museum", StepFree: true}, 0, 0, false},
		{"round trip", Request{From: "station", Via: "garden", To: "station"}, 520, 0, true},
		{"trivial", Request{From: "market", To: "market"}, 0, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := g.Plan(t.Context(), tc.request)
			if err != nil || r.Found != tc.found || r.Meters != tc.meters || r.Stairs != tc.steps {
				t.Fatalf("got %+v, error %v", r, err)
			}
			if !r.Found && (len(r.Stops)+len(r.Segments) > 0 || r.Stops == nil || r.Segments == nil) {
				t.Fatal("unreachable routes need empty arrays")
			}
		})
	}
}

// Floyd–Warshall is independent of the heap and predecessor logic. Check every
// pair, including reversed edges, and reconstruct costs from the returned IDs.
func TestAllPairs(t *testing.T) {
	g := demo(t)
	for _, free := range []bool{false, true} {
		for mask := 0; mask < 8; mask++ {
			var closed []string
			for i, id := range []string{"willow-bridge", "stone-bridge", "sun-bridge"} {
				if mask&(1<<i) != 0 {
					closed = append(closed, id)
				}
			}
			t.Run(fmt.Sprintf("free=%v/bridges=%03b", free, mask), func(t *testing.T) {
				t.Parallel()
				checkPairs(t, g, free, closed)
			})
		}
	}
}

func checkPairs(t *testing.T, g *Graph, free bool, closed []string) {
	t.Helper()
	const inf = math.MaxInt / 4
	places := g.network.Places
	index := map[string]int{}
	dist := make([][]int, len(places))
	for i, p := range places {
		index[p.ID] = i
		dist[i] = make([]int, len(places))
		for j := range places {
			if i != j {
				dist[i][j] = inf
			}
		}
	}
	for _, e := range g.network.Edges {
		if (free && e.Stairs != 0) || slices.Contains(closed, e.ID) {
			continue
		}
		a, b := index[e.From], index[e.To]
		dist[a][b] = min(dist[a][b], e.Meters)
		if !e.OneWay {
			dist[b][a] = min(dist[b][a], e.Meters)
		}
	}
	for k := range places {
		for i := range places {
			for j := range places {
				dist[i][j] = min(dist[i][j], dist[i][k]+dist[k][j])
			}
		}
	}
	for i, a := range places {
		for j, b := range places {
			r, err := g.Plan(t.Context(), Request{From: a.ID, To: b.ID, StepFree: free, Closed: closed})
			if err != nil || r.Found != (dist[i][j] < inf) || (r.Found && r.Meters != dist[i][j]) {
				t.Fatalf("%s -> %s: want %d got %+v, %v", a.ID, b.ID, dist[i][j], r, err)
			}
			if !r.Found {
				continue
			}
			if len(r.Segments)+1 != len(r.Stops) || r.Stops[0] != a.ID || r.Stops[len(r.Stops)-1] != b.ID {
				t.Fatal(r)
			}
			meters, stairs := 0, 0
			for k, id := range r.Segments {
				e := g.edges[id]
				from, to := r.Stops[k], r.Stops[k+1]
				if !(e.From == from && e.To == to || !e.OneWay && e.From == to && e.To == from) || slices.Contains(closed, id) {
					t.Fatal(r)
				}
				meters += e.Meters
				stairs += e.Stairs
			}
			if meters != r.Meters || stairs != r.Stairs || free && stairs != 0 {
				t.Fatal(r)
			}
		}
	}
}

func TestInvalidRequests(t *testing.T) {
	g := demo(t)
	for _, req := range []Request{
		{From: "unknown", To: "tower"},
		{From: "tower", To: "station", Via: "missing"},
		{From: "tower", To: "station", Closed: []string{"not-an-edge"}},
	} {
		if _, err := g.Plan(t.Context(), req); err == nil {
			t.Errorf("should reject %+v", req)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := g.Plan(ctx, Request{From: "station", To: "tower"}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestLoadAndTies(t *testing.T) {
	const data = `{"id":"test","name":"Test","places":[{"id":"a","name":"A"},{"id":"b","name":"B"}],
    "edges":[{"id":"z","from":"a","to":"b","name":"Z","meters":5,"oneWay":true},
             {"id":"r","from":"a","to":"b","name":"R","meters":5,"oneWay":true},
             {"id":"d","from":"a","to":"b","name":"D","meters":5,"stairs":1,"oneWay":true}]}`
	g, err := Load(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	r, err := g.Plan(t.Context(), Request{From: "a", To: "b"})
	if err != nil || !slices.Equal(r.Segments, []string{"r"}) {
		t.Fatal(r, err)
	}
	checkPairs(t, g, false, nil)
	for _, bad := range []string{
		data + " {}", "{", "{}", strings.Replace(data, `"id":"b"`, `"id":"a"`, 1),
		strings.Replace(data, `"from":"a"`, `"from":"x"`, 1), strings.Replace(data, `"meters":5`, `"meters":0`, 1),
		strings.Replace(data, `"oneWay"`, `"onewayy"`, 1), strings.Replace(data, `"id":"d"`, `"id":"r"`, 1),
	} {
		if _, err := Load(strings.NewReader(bad)); err == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
}

func TestSearch(t *testing.T) {
	g := demo(t)
	for q, want := range map[string]int{"公园": 2, "  SoUth STATION ": 1, "": 16, "火车站": 1, "no such place": 0, "market": 1} {
		if got := len(g.Search(q).Places); got != want {
			t.Errorf("%q: got %d, want %d", q, got, want)
		}
	}
	p := g.Search("station").Places[0]
	p.Aliases[0] = "changed"
	if len(g.Search("火车站").Places) != 1 {
		t.Fatal("search mutated the network")
	}
}

func BenchmarkPlan(b *testing.B) {
	g := demo(b)
	req := Request{From: "station", To: "museum", StepFree: true}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := g.Plan(b.Context(), req); err != nil {
			b.Fatal(err)
		}
	}
}
