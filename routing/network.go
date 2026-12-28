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
	"sync"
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

// Graph is read-only after loading. Plan and Search keep per-call state separate.
type Graph struct {
	network Network
	next    map[string][]arc
	edges   map[string]*Edge
	index   func() placeIndex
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
	g := &Graph{network: n, next: make(map[string][]arc, len(n.Places)), edges: make(map[string]*Edge, len(n.Edges))}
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
	// Loading a map solely to plan or dump it does not need a name index.
	g.index = sync.OnceValue(g.buildIndex)
	return g, nil
}

// JSON serializes a copy of the network, including diagram geometry.
func (g *Graph) JSON() ([]byte, error) { return json.Marshal(g.network) }
