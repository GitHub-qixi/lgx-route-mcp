package routing

import (
	"slices"
	"strings"
)

type Matches struct {
	Network string  `json:"network"`
	Places  []Place `json:"places"`
}

// The exact table holds positions in source order. The per-place terms
// support arbitrary fragments without materializing every possible substring.
type placeIndex struct {
	exact map[string][]int
	terms [][]string
}

func (g *Graph) buildIndex() placeIndex {
	locations := g.network.Places
	total := 2 * len(locations)
	for _, p := range locations {
		total += len(p.Aliases)
	}
	labels := make([]string, 0, total)
	positions := make([]int, len(locations))
	idx := placeIndex{
		exact: make(map[string][]int, min(total, 4*len(locations))),
		terms: make([][]string, len(locations)),
	}
	for i, p := range locations {
		start := len(labels)
		labels = append(labels, p.ID, strings.ToLower(p.Name))
		for _, alias := range p.Aliases {
			labels = append(labels, strings.ToLower(alias))
		}
		idx.terms[i] = labels[start:len(labels):len(labels)]

		// A position is shared by all unique labels of the place. Limit the
		// capacity so appending a second match cannot overwrite a neighbour.
		positions[i] = i
		single := positions[i : i+1 : i+1]

		// IDs take priority over every name and alias, even for a later place.
		idx.exact[p.ID] = single
		for _, key := range idx.terms[i][1:] {
			if _, id := g.next[key]; id || key == "" {
				continue
			}
			group := idx.exact[key]
			if len(group) == 0 {
				idx.exact[key] = single
			} else if group[len(group)-1] != i {
				idx.exact[key] = append(group, i)
			}
		}
	}
	return idx
}

// Search prefers exact IDs, then exact names and aliases, then substring matches.
// An empty query lists the network. Callers own the returned aliases.
func (g *Graph) Search(query string) Matches {
	q := strings.ToLower(strings.TrimSpace(query))
	var idx placeIndex
	var direct []int
	capacity := len(g.network.Places)
	if q != "" {
		idx = g.index()
		direct = idx.exact[q]
		capacity = len(direct)
	}
	out := Matches{Network: g.network.ID, Places: make([]Place, 0, capacity)}
	add := func(i int) {
		p := g.network.Places[i]
		p.Aliases = slices.Clone(p.Aliases)
		out.Places = append(out.Places, p)
	}
	if q == "" {
		for i := range g.network.Places {
			add(i)
		}
		return out
	}
	if len(direct) > 0 {
		for _, i := range direct {
			add(i)
		}
		return out
	}
	for i, terms := range idx.terms {
		for _, key := range terms {
			if strings.Contains(key, q) {
				add(i)
				break
			}
		}
	}
	return out
}
