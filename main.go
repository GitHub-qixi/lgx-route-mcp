// Copyright 2025 The Go MCP SDK Authors. All rights reserved.
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.
//
// Modified by qixi in 2026 from examples/server/hello/main.go. The greeting
// service is replaced with typed, read-only routing tools and a CLI.
// See third_party/go-sdk.LICENSE for the original licensing terms.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"strings"

	"github.com/GitHub-qixi/lgx-route-mcp/routing"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const version = "0.3.0"

type searchInput struct {
	Query string `json:"query" jsonschema:"Place ID, name or alias. Use an empty string to list all places."`
}

func newServer(g *routing.Graph) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "lgx-route-mcp", Version: version}, nil)
	local := false
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &local}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "search_places",
		Description: "Resolve place IDs in the loaded walking network. Ask for clarification when several places match.",
		Annotations: readOnly,
	}, func(_ context.Context, _ *mcp.CallToolRequest, in searchInput) (*mcp.CallToolResult, routing.Matches, error) {
		return nil, g.Search(in.Query), nil
	})
	mcp.AddTool(s, &mcp.Tool{
		Name:        "plan_route",
		Description: "Find the shortest walk for canonical place IDs. When found is false, report no route without relaxing constraints. The default map is fictional.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in routing.Request) (*mcp.CallToolResult, routing.Route, error) {
		r, err := g.Plan(ctx, in)
		return nil, r, err
	})
	return s
}

func load(path string) (*routing.Graph, error) {
	if path == "" {
		return routing.Demo()
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return routing.Load(f)
}

func run(ctx context.Context, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("lgx-route-mcp", flag.ContinueOnError)
	showVersion := flags.Bool("version", false, "print the MCP server version")
	file := flags.String("network", "", "load a custom walking network from JSON")
	dump := flags.Bool("dump", false, "print the network as JSON")
	search := flags.String("search", "", "match a place name or alias")
	text := flags.Bool("text", false, "show place IDs or a readable itinerary instead of JSON")
	flags.Usage = func() {
		fmt.Fprint(flags.Output(), `lgx-route-mcp — walking routes on a local network

  lgx-route-mcp                                       MCP server (stdio)
  lgx-route-mcp -search 公园 -text                     find place IDs
  lgx-route-mcp -from station -to museum -step-free -text
  lgx-route-mcp -network examples/campus.json -from gate -to lab

Omit -text for JSON. The sample networks are fictional.

`)
		flags.PrintDefaults()
	}
	var req routing.Request
	flags.StringVar(&req.From, "from", "", "origin place ID")
	flags.StringVar(&req.To, "to", "", "destination place ID")
	flags.StringVar(&req.Via, "via", "", "intermediate place ID")
	flags.BoolVar(&req.StepFree, "step-free", false, "exclude all segments with stairs")
	closed := flags.String("closed", "", "comma-separated closed segment IDs")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	if *showVersion {
		if flags.NFlag() != 1 {
			return errors.New("use -version by itself")
		}
		_, err := fmt.Fprintln(out, version)
		return err
	}
	g, err := load(*file)
	if err != nil {
		return err
	}
	var lookup, plan bool
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "search":
			lookup = true
		case "from", "to", "via", "step-free", "closed":
			plan = true
		}
	})
	if (*dump && (lookup || plan)) || lookup && plan {
		return errors.New("choose one of -dump, -search or route planning")
	}
	if *text && !lookup && !plan {
		return errors.New("-text requires -search or a route with -from and -to")
	}
	enc := json.NewEncoder(out)
	switch {
	case *dump:
		b, err := g.JSON()
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, string(b))
		return err
	case lookup:
		m := g.Search(*search)
		if *text {
			_, err = io.WriteString(out, placeText(m))
			return err
		}
		return enc.Encode(m)
	case plan:
		if req.From == "" || req.To == "" {
			return errors.New("route planning requires -from and -to")
		}
		if *closed != "" {
			req.Closed = strings.Split(*closed, ",")
		}
		r, err := g.Plan(ctx, req)
		if err != nil {
			return err
		}
		if *text {
			_, err = io.WriteString(out, routeText(g, req, r))
			return err
		}
		return enc.Encode(r)
	default:
		return newServer(g).Run(ctx, &mcp.StdioTransport{MaxLineLength: 1 << 20})
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout); err != nil && !errors.Is(err, flag.ErrHelp) && !errors.Is(err, context.Canceled) {
		log.Print(err)
		os.Exit(1)
	}
}
