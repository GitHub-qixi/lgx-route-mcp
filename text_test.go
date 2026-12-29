package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestTextMode(t *testing.T) {
	for _, tt := range []struct{ args, want string }{
		{"-search 公园", "willow  柳堤公园\npark  滨江公园\n"},
		{"-search somewhere-else", "未找到地点"},
		{"-from station -to museum -step-free", "避开台阶  1440 米 · 0 级台阶\n南站 → 花园 → 滨江公园 → 书店 → 美术馆\n"},
		{"-from station -to museum -step-free -closed sun-bridge", "封闭  sun-bridge"},
		{"-from station -to station", "最短路线  0 米 · 0 级台阶\n南站\n"},
		{"-from station -to deck -via garden -step-free", "当前条件下不可达\n请求  南站 → 花园 → 观景台"},
		{"-network examples/campus.json -from gate -to lab -step-free", "82 米 · 0 级台阶\n校门 → 咖啡馆 → 实验室"},
	} {
		var out bytes.Buffer
		err := run(t.Context(), append(strings.Fields(tt.args), "-text"), &out)
		if err != nil || !strings.Contains(out.String(), tt.want) {
			t.Errorf("%s: %q %v", tt.args, out.String(), err)
		}
		out.Reset()
		if err := run(t.Context(), strings.Fields(tt.args), &out); err != nil || !json.Valid(out.Bytes()) {
			t.Errorf("JSON for %s: %s %v", tt.args, out.String(), err)
		}
	}
	for _, args := range [][]string{{"-text"}, {"-text", "-dump"}, {"-text", "-version"}, {"-text", "-from", "x", "-to", "museum"}} {
		var out bytes.Buffer
		if err := run(t.Context(), args, &out); err == nil || out.Len() != 0 {
			t.Errorf("invalid %v: %s", args, out.String())
		}
	}
	if got := label("公\r\n园\x1b[0m\tA"); got != "公 园 [0m A" {
		t.Errorf("unsafe label %q", got)
	}
}
