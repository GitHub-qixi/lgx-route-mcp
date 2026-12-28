package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/GitHub-qixi/lgx-route-mcp/routing"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMCP(t *testing.T) {
	ctx := t.Context()
	g, err := routing.Demo()
	if err != nil {
		t.Fatal(err)
	}
	a, b := mcp.NewInMemoryTransports()
	server, err := newServer(g).Connect(ctx, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	client, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	list, err := client.ListTools(ctx, nil)
	if err != nil || len(list.Tools) != 2 {
		t.Fatalf("tools: %+v, err %v", list, err)
	}
	for _, tool := range list.Tools {
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint || tool.OutputSchema == nil {
			t.Fatalf("tool: %+v", tool)
		}
	}
	for _, tt := range []struct {
		name     string
		args     map[string]any
		contains string
		bad      bool
	}{
		{"search_places", map[string]any{"query": "南站"}, `"id":"station"`, false},
		{"search_places", map[string]any{"query": "公园"}, `"id":"willow"`, false},
		{"search_places", map[string]any{"query": "公园"}, `"id":"park"`, false},
		{"plan_route", map[string]any{"from": "station", "to": "museum", "stepFree": true}, `"meters":1440`, false},
		{"plan_route", map[string]any{"from": "station", "to": "deck", "stepFree": true}, `"found":false`, false},
		{"plan_route", map[string]any{"from": "station", "to": "oops"}, "", true},
		{"plan_route", map[string]any{"from": "station"}, "", true},
	} {
		out, err := client.CallTool(ctx, &mcp.CallToolParams{Name: tt.name, Arguments: tt.args})
		if err != nil && tt.bad {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(out.StructuredContent)
		if err != nil || out.IsError != tt.bad || !strings.Contains(string(data), tt.contains) {
			t.Fatalf("%s %+v: %s, result %+v, err %v", tt.name, tt.args, data, out, err)
		}
	}
}

func TestCLI(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"-version"}, version},
		{[]string{"-version", "-dump"}, ""},
		{[]string{"-dump"}, `"id":"qichuan-v1"`},
		{[]string{"-search", "大学"}, `"id":"campus"`},
		{[]string{"-network", "routing/qichuan.json", "-from", "station", "-to", "museum", "-closed", "sun-bridge,stone-bridge"}, `"meters":1465`},
		{[]string{"-from", "station"}, ""},
		{[]string{"-from", "", "-to", ""}, ""},
		{[]string{"-network", "missing.json"}, ""},
		{[]string{"-search", "station", "-dump"}, ""},
		{[]string{"-from", "station", "-to", "nowhere"}, ""},
		{[]string{"extra"}, ""},
	} {
		var b bytes.Buffer
		err := run(t.Context(), tc.args, &b)
		if (err != nil) != (tc.want == "") || !strings.Contains(b.String(), tc.want) {
			t.Fatalf("%v returned %v, %s", tc.args, err, b.String())
		}
	}
}
