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

func main() {
	g, err := routing.Demo()
	if err != nil {
		panic(err)
	}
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
	js.Global().Set("lgxPlan", plan)
	select {}
}
