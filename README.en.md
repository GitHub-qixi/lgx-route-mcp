# lgx-route-mcp

A local Go route planner exposed over MCP stdio, a CLI and WebAssembly. A staircase is a hard constraint when `stepFree` is enabled. If every possible path has stairs, the planner returns `found: false`.

[Interactive map](https://github-qixi.github.io/lgx-route-studio/) · [Python agent](https://github.com/GitHub-qixi/lgx-route-agent) · [中文](README.md)

## Try it

With Go 1.26+ and your Go binary directory on PATH, run the commands below.

```sh
go install github.com/GitHub-qixi/lgx-route-mcp@v0.2.0
lgx-route-mcp -version
lgx-route-mcp -search "south station"
lgx-route-mcp -from station -to museum
lgx-route-mcp -from station -to museum -step-free
lgx-route-mcp -from station -to museum -step-free -closed sun-bridge
```

The shortest path is 1,140 m with 36 steps. The step-free path is 1,440 m, or 1,465 m with the southern bridge closed. The city is fictional. Stairs are the only accessibility constraint in the dataset.

## MCP

Launch `lgx-route-mcp` without arguments as a stdio server. Use `search_places` with `{"query":"art museum"}` to resolve an ID. The `plan_route` tool accepts `from` and `to` IDs, an optional `via` ID, `stepFree` and `closed` edge IDs. Unknown inputs are tool errors. A valid disconnected route has empty `stops` and `segments` arrays.

Pass `-network examples/campus.json` for a [custom graph](examples/campus.json). Edge distances are explicit, independent of diagram coordinates. The solver minimizes distance, breaking ties by stair count. Edges are bidirectional unless `oneWay` is true.

## Verify

Run `go test -cover ./...` and `go vet ./...`. An independent Floyd–Warshall oracle checks 4,096 combinations of endpoints, closures and step policies on the built-in map. See [routing](routing/plan.go) for the heap implementation and [cmd/wasm](cmd/wasm/main.go) for the browser bridge.

The browser bridge exports `lgxSearch(name)` and `lgxPlan(requestJSON)`, both returning JSON strings. Its [Node tests](cmd/wasm/main_test.go) invoke the exported functions and compare their outputs to the Go graph in the same process.

```sh
GOOS=js GOARCH=wasm go test -exec="node test-runner.cjs" ./cmd/wasm
```

The server bootstrap adapts the official Go MCP SDK hello example. See [NOTICE](NOTICE) and the [upstream license](third_party/go-sdk.LICENSE). Original contributions use [Apache-2.0](LICENSE).
