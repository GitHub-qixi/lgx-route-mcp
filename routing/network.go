// Package routing searches finite pedestrian networks with explicit step constraints.
package routing

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
)

//go:embed qichuan.json
var example []byte

// Coordinates belong to the diagram, not a geographic coordinate system.
type Place struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	X       int      `json:"x"`
	Y       int      `json:"y"`
	Aliases []string `json:"aliases,omitempty"`
}

type Edge struct {
	ID     string   `json:"id"`
	From   string   `json:"from"`
	To     string   `json:"to"`
	Name   string   `json:"name"`
	Meters int      `json:"meters"`
	Stairs int      `json:"stairs"`
	OneWay bool     `json:"oneWay,omitempty"`
	Shape  [][2]int `json:"shape,omitempty"`
}

type Network struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Places []Place `json:"places"`
	Edges  []Edge  `json:"edges"`
}

type arc struct {
	to   string
	edge *Edge
}

// Graph is safe for concurrent queries. All per-request state lives in Plan.
type Graph struct {
	network Network
	next    map[string][]arc
	edges   map[string]*Edge
}

var validID = regexp.MustCompile("^[a-z0-9][a-z0-9_-]{0,63}$")

// Demo returns the embedded, fictional Qichuan network.
func Demo() (*Graph, error) { return Load(bytes.NewReader(example)) }

// Load rejects malformed files and ambiguous edge IDs before serving requests.
func Load(r io.Reader) (*Graph, error) {
	const limit = 8 << 20
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, errors.New("network exceeds 8 MiB")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	var n Network
	if err := d.Decode(&n); err != nil {
		return nil, fmt.Errorf("decode network: %w", err)
	}
	if d.Decode(new(any)) != io.EOF {
		return nil, errors.New("expected a single JSON object")
	}
	if !validID.MatchString(n.ID) || strings.TrimSpace(n.Name) == "" || len(n.Places) == 0 || len(n.Places) > 10000 {
		return nil, errors.New("network needs an id, name and 1–10000 places")
	}
	g := &Graph{n, make(map[string][]arc, len(n.Places)), make(map[string]*Edge, len(n.Edges))}
	for _, p := range n.Places {
		_, exists := g.next[p.ID]
		if !validID.MatchString(p.ID) || strings.TrimSpace(p.Name) == "" || exists {
			return nil, fmt.Errorf("invalid or duplicate place %q", p.ID)
		}
		g.next[p.ID] = nil
	}
	for i := range n.Edges {
		e := &n.Edges[i]
		_, a := g.next[e.From]
		_, b := g.next[e.To]
		if !a || !b || e.From == e.To {
			return nil, fmt.Errorf("invalid endpoints for %q", e.ID)
		}
		if !validID.MatchString(e.ID) || strings.TrimSpace(e.Name) == "" || g.edges[e.ID] != nil ||
			e.Meters <= 0 || e.Meters > 100000 || e.Stairs < 0 || e.Stairs > 100000 {
			return nil, fmt.Errorf("invalid or duplicate edge %q", e.ID)
		}
		g.edges[e.ID] = e
		g.next[e.From] = append(g.next[e.From], arc{e.To, e})
		if !e.OneWay {
			g.next[e.To] = append(g.next[e.To], arc{e.From, e})
		}
	}
	for _, adj := range g.next {
		slices.SortFunc(adj, func(a, b arc) int { return strings.Compare(a.edge.ID, b.edge.ID) })
	}
	return g, nil
}

// JSON serializes a copy of the network, including diagram geometry.
func (g *Graph) JSON() ([]byte, error) { return json.Marshal(g.network) }

type Matches struct {
	Network string  `json:"network"`
	Places  []Place `json:"places"`
}

// Search prefers exact IDs, then exact names and aliases, then substring matches.
func (g *Graph) Search(query string) Matches {
	q := strings.ToLower(strings.TrimSpace(query))
	out := Matches{g.network.ID, []Place{}}
	best := 3
	for _, p := range g.network.Places {
		rank := 3
		if p.ID == q {
			rank = 0
		}
		for _, s := range append([]string{p.Name, p.ID}, p.Aliases...) {
			s = strings.ToLower(s)
			if s == q && q != "" {
				rank = min(rank, 1)
			}
			if strings.Contains(s, q) {
				rank = min(rank, 2)
			}
		}
		if rank >= 3 || rank > best {
			continue
		}
		if rank < best {
			out.Places = out.Places[:0]
			best = rank
		}
		p.Aliases = slices.Clone(p.Aliases)
		out.Places = append(out.Places, p)
	}
	return out
}
