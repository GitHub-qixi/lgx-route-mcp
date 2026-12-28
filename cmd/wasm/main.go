//go:build js && wasm

// This bridge deliberately imports only routing, keeping the MCP server, network
// stack and CLI out of the browser binary.
package main

import (
	"context"
	"encoding/json"
	"syscall/js"

	"github.com/GitHub-qixi/lgx-route-mcp/routing"
)

// bind registers the same two operations used by MCP. The worker owns both
// functions for its lifetime. Tests can release them without trapping main.
func bind(g *routing.Graph) func() {
	search := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeString {
			return `{"error":"expected a place name"}`
		}
		data, _ := json.Marshal(g.Search(args[0].String()))
		return string(data)
	})
	plan := js.FuncOf(func(_ js.Value, args []js.Value) any {
		var req routing.Request
		if len(args) != 1 || json.Unmarshal([]byte(args[0].String()), &req) != nil {
			return `{"error":"invalid route request"}`
		}
		route, err := g.Plan(context.Background(), req)
		if err != nil {
			data, _ := json.Marshal(map[string]string{"error": err.Error()})
			return string(data)
		}
		data, _ := json.Marshal(route)
		return string(data)
	})
	js.Global().Set("lgxSearch", search)
	js.Global().Set("lgxPlan", plan)
	return func() {
		js.Global().Delete("lgxSearch")
		js.Global().Delete("lgxPlan")
		search.Release()
		plan.Release()
	}
}

func main() {
	g, err := routing.Demo()
	if err != nil {
		panic(err)
	}
	bind(g)
	select {}
}
