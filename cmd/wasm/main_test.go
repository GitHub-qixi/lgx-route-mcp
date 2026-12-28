//go:build js && wasm

package main

import (
	"encoding/json"
	"reflect"
	"syscall/js"
	"testing"

	"github.com/GitHub-qixi/lgx-route-mcp/routing"
)

// Execute the exported JS callbacks inside the Go distribution's Node runner.
func TestBrowserTools(t *testing.T) {
	g, err := routing.Demo()
	if err != nil {
		t.Fatal(err)
	}
	release := bind(g)
	defer release()
	for _, query := range []string{"公园", "火车站", "  Art Museum ", "missing", ""} {
		result := js.Global().Call("lgxSearch", query).String()
		var matches routing.Matches
		if err := json.Unmarshal([]byte(result), &matches); err != nil || !reflect.DeepEqual(matches, g.Search(query)) {
			t.Fatalf("search %q returned %s (%v)", query, result, err)
		}
	}
	for _, target := range []string{"museum", "deck"} {
		req := routing.Request{From: "station", To: target, StepFree: true, Closed: []string{"sun-bridge"}}
		raw, err := json.Marshal(req)
		if err != nil {
			t.Fatal(err)
		}
		result := js.Global().Call("lgxPlan", string(raw)).String()
		want, err := g.Plan(t.Context(), req)
		if err != nil {
			t.Fatal(err)
		}
		var got routing.Route
		if err := json.Unmarshal([]byte(result), &got); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("plan %s returned %s (%v)", target, result, err)
		}
	}
	for _, call := range []struct {
		name string
		arg  any
	}{{"lgxPlan", "{"}, {"lgxPlan", "{}"}, {"lgxSearch", 4}} {
		var result map[string]string
		raw := js.Global().Call(call.name, call.arg).String()
		if json.Unmarshal([]byte(raw), &result) != nil || result["error"] == "" {
			t.Fatalf("%s: invalid value accepted: %s", call.name, raw)
		}
	}
}
