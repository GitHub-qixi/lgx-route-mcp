# lgx-route-mcp

A local Go route planner exposed over MCP stdio, a CLI and WebAssembly. A staircase is a hard constraint when `stepFree` is enabled. If every possible path has stairs, the planner returns `found: false`.

[Interactive map](https://github-qixi.github.io/lgx-route-studio/?lang=en) · [Python agent](https://github.com/GitHub-qixi/lgx-route-agent) · [中文](README.md)

## Try it

On **Windows x64**, download the [portable zip](https://github.com/GitHub-qixi/lgx-route-mcp/releases/tag/v0.2.1) and open PowerShell in the extracted folder. The executable is unsigned. Its release page lists the archive’s SHA-256. The second command returns a step-free campus route of 82 m.

```powershell
.\lgx-route-mcp.exe -version
.\lgx-route-mcp.exe -network .\examples\campus.json -from gate -to lab -step-free
```

With Go 1.26+ and your Go binary directory on PATH, run the commands below.

```sh
go install github.com/GitHub-qixi/lgx-route-mcp@v0.2.1
lgx-route-mcp -version
lgx-route-mcp -search "south station"
lgx-route-mcp -from station -to museum
lgx-route-mcp -from station -to museum -step-free
lgx-route-mcp -from station -to museum -step-free -closed sun-bridge
```

The shortest path is 1,140 m with 36 steps. The step-free path is 1,440 m, or 1,465 m with Sun Bridge closed. The city is fictional. Stairs are the only accessibility constraint in the dataset.

## MCP

With the [Python agent](https://github.com/GitHub-qixi/lgx-route-agent/releases/tag/v0.3.0) installed, choose Willow Park and open the resulting route on the map.

```powershell
$env:LGX_ROUTE_MCP = (Resolve-Path .\lgx-route-mcp.exe).Path
lgx-route-agent "Park to Museum, step-free" --choose willow --lang en --map-link
```

Launch `lgx-route-mcp` without arguments as a stdio server. Use `search_places` with `{"query":"art museum"}` to resolve an ID. The `plan_route` tool accepts `from` and `to` IDs, an optional `via` ID, `stepFree` and `closed` edge IDs. Unknown inputs are tool errors. A valid disconnected route has empty `stops` and `segments` arrays.

Pass `-network examples/campus.json` for a [custom graph](examples/campus.json). Edge distances are explicit, independent of diagram coordinates. The solver minimizes distance, breaking ties by stair count. Edges are bidirectional unless `oneWay` is true.

## Verify

Run `go test -cover ./...` and `go vet ./...`. An independent Floyd–Warshall oracle checks 4,096 combinations of endpoints, closures and step policies on the built-in map. See [routing](routing/plan.go) for the heap implementation and [cmd/wasm](cmd/wasm/main.go) for the browser bridge.

The [search benchmarks](docs/search.md) compare the first lookup and repeated lookups on 16 and 10,000 places. To exercise concurrent search and route planning with a supported C compiler, run `go test -race -count=3 ./...`.

The browser bridge exports `lgxSearch(name)` and `lgxPlan(requestJSON)`, both returning JSON strings. Its [Node tests](cmd/wasm/main_test.go) invoke the exported functions and compare their outputs to the Go graph in the same process.

```sh
GOOS=js GOARCH=wasm go test -exec="node test-runner.cjs" ./cmd/wasm
```

The server bootstrap adapts the official Go MCP SDK hello example. See [NOTICE](NOTICE) and the [upstream license](third_party/go-sdk.LICENSE). Original contributions use [Apache-2.0](LICENSE).
