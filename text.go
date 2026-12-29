package main

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/GitHub-qixi/lgx-route-mcp/routing"
)

// User-supplied place names must stay on one line, even in a terminal.
func label(name string) string {
	return strings.Join(strings.FieldsFunc(name, func(r rune) bool {
		return unicode.IsSpace(r) || !unicode.IsPrint(r)
	}), " ")
}

func placeText(m routing.Matches) string {
	if len(m.Places) == 0 {
		return "未找到地点。可用 -search \"\" 列出全部地点。\n"
	}
	var b strings.Builder
	for _, p := range m.Places {
		fmt.Fprintf(&b, "%s  %s\n", p.ID, label(p.Name))
	}
	return b.String()
}

func routeText(g *routing.Graph, q routing.Request, r routing.Route) string {
	mode := "最短路线"
	if q.StepFree {
		mode = "避开台阶"
	}
	var b strings.Builder
	if !r.Found {
		fmt.Fprintf(&b, "%s  当前条件下不可达\n", mode)
	} else {
		fmt.Fprintf(&b, "%s  %d 米 · %d 级台阶\n", mode, r.Meters, r.Stairs)
	}
	ids := r.Stops
	if !r.Found {
		ids = []string{q.From}
		if q.Via != "" {
			ids = append(ids, q.Via)
		}
		ids = append(ids, q.To)
		b.WriteString("请求  ")
	}
	for i, id := range ids {
		if i > 0 {
			if i%5 == 0 {
				b.WriteString("\n   → ")
			} else {
				b.WriteString(" → ")
			}
		}
		// Plan has already validated these IDs against this graph. Exact IDs
		// take precedence over aliases, even when two places share a name.
		place := g.Search(id).Places[0]
		name := label(place.Name)
		if name == "" {
			name = place.ID
		}
		b.WriteString(name)
	}
	b.WriteByte('\n')
	if len(q.Closed) > 0 {
		fmt.Fprintf(&b, "封闭  %s\n", strings.Join(q.Closed, ", "))
	}
	return b.String()
}
