package routing

import (
	"cmp"
	"container/heap"
	"context"
	"fmt"
	"slices"
)

// Request uses canonical IDs. A closure is absolute, including on both legs of a via route.
type Request struct {
	From     string   `json:"from" jsonschema:"Origin place ID returned by search_places"`
	To       string   `json:"to" jsonschema:"Destination place ID"`
	Via      string   `json:"via,omitempty" jsonschema:"Optional intermediate place ID"`
	StepFree bool     `json:"stepFree,omitempty" jsonschema:"Disallow every edge that contains stairs"`
	Closed   []string `json:"closed,omitempty" jsonschema:"Edge IDs to remove for this request only"`
}

type Route struct {
	Network  string   `json:"network"`
	Found    bool     `json:"found"`
	Meters   int      `json:"meters"`
	Stairs   int      `json:"stairs"`
	Stops    []string `json:"stops"`
	Segments []string `json:"segments"`
}

type cost struct{ meters, stairs int }

func (c cost) compare(b cost) int {
	return cmp.Or(cmp.Compare(c.meters, b.meters), cmp.Compare(c.stairs, b.stairs))
}

type candidate struct {
	place string
	cost
}
type queue []candidate

func (q queue) Len() int { return len(q) }
func (q queue) Less(i, j int) bool {
	return cmp.Or(q[i].compare(q[j].cost), cmp.Compare(q[i].place, q[j].place)) < 0
}
func (q queue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)   { *q = append(*q, x.(candidate)) }
func (q *queue) Pop() any {
	last := len(*q) - 1
	x := (*q)[last]
	*q = (*q)[:last]
	return x
}

// Plan minimizes distance, then stairs. A valid but impossible request returns
// Found=false with no partial itinerary. It never silently relaxes a constraint.
func (g *Graph) Plan(ctx context.Context, req Request) (Route, error) {
	points := []string{req.From}
	if req.Via != "" {
		points = append(points, req.Via)
	}
	points = append(points, req.To)
	for _, p := range points {
		if _, ok := g.next[p]; !ok {
			return Route{}, fmt.Errorf("unknown place %q", p)
		}
	}
	closed := make(map[string]bool, len(req.Closed))
	for _, id := range req.Closed {
		if g.edges[id] == nil {
			return Route{}, fmt.Errorf("unknown closed edge %q", id)
		}
		closed[id] = true
	}
	result := Route{Network: g.network.ID, Found: true, Stops: []string{req.From}, Segments: []string{}}
	for i, to := range points[1:] {
		path, ok, err := g.shortest(ctx, points[i], to, req.StepFree, closed)
		if err != nil {
			return Route{}, err
		}
		if !ok {
			return Route{Network: g.network.ID, Stops: []string{}, Segments: []string{}}, nil
		}
		for _, a := range path {
			result.Stops = append(result.Stops, a.to)
			result.Segments = append(result.Segments, a.edge.ID)
			result.Meters += a.edge.Meters
			result.Stairs += a.edge.Stairs
		}
	}
	return result, nil
}

func (g *Graph) shortest(ctx context.Context, from, to string, stepFree bool, closed map[string]bool) ([]arc, bool, error) {
	best := map[string]cost{from: {}}
	prev := map[string]arc{}
	q := queue{{place: from}}
	for q.Len() > 0 {
		if err := ctx.Err(); err != nil {
			return nil, false, err
		}
		cur := heap.Pop(&q).(candidate)
		if best[cur.place] != cur.cost {
			continue
		}
		if cur.place == to {
			var path []arc
			for id := to; id != from; {
				back := prev[id]
				path = append(path, arc{id, back.edge})
				id = back.to
			}
			slices.Reverse(path)
			return path, true, nil
		}
		for _, a := range g.next[cur.place] {
			if closed[a.edge.ID] || (stepFree && a.edge.Stairs > 0) {
				continue
			}
			next := cost{cur.meters + a.edge.Meters, cur.stairs + a.edge.Stairs}
			if known, ok := best[a.to]; ok && next.compare(known) >= 0 {
				continue
			}
			best[a.to] = next
			prev[a.to] = arc{cur.place, a.edge}
			heap.Push(&q, candidate{a.to, next})
		}
	}
	return nil, false, nil
}
