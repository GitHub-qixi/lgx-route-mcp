# lgx-route-mcp

A Go walking router for MCP clients, terminals and browsers. Resolve names with `search_places`, then call `plan_route` with the selected IDs. Both tools are read-only.

[Try the map](https://github-qixi.github.io/lgx-route-studio/?lang=en) · [Tool replay](https://github-qixi.github.io/lgx-route-studio/?lang=en#trace) · [Windows x64](https://github.com/GitHub-qixi/lgx-route-mcp/releases/latest) · [中文](README.md)

## Close a bridge

From this repository with Go 1.26+, run the first command for JSON. Add `-text` for the distance, step count and stops with local place names.

```sh
go run . -from station -to museum -step-free
go run . -from station -to museum -step-free -closed sun-bridge -text
```

Avoiding 36 steps changes the distance from 1,140 to 1,440 m. [Closing Sun Bridge](https://github-qixi.github.io/lgx-route-studio/?lang=en#from=station&to=museum&mode=free&closed=sun-bridge) adds another 25 m. The city is fictional and the planner only checks for steps.

Windows users can unzip the [unsigned binary](https://github.com/GitHub-qixi/lgx-route-mcp/releases/latest) and replace `go run .` with `.\lgx-route-mcp.exe`. The release lists its SHA-256. To install from source, use `go install github.com/GitHub-qixi/lgx-route-mcp@v0.3.0`.

## Run as an MCP server

Launch `lgx-route-mcp` without arguments to use stdio. Set `command` to an absolute path if needed.

```json
{ "mcpServers": { "qichuan": { "command": "lgx-route-mcp" } } }
```

The [Python agent](https://github.com/GitHub-qixi/lgx-route-agent/blob/main/README.en.md) asks for confirmation when a query returns multiple places. The planner accepts an optional `via` ID, `closed` segment IDs and `stepFree`. Invalid IDs are errors. A valid but unreachable walk returns `found: false` with empty stop and segment lists.

Use `-network examples/campus.json` for a [custom graph](examples/campus.json). Edge lengths are explicit. Edges are bidirectional unless `oneWay` is set. The solver minimizes distance, breaking ties by step count.

## Verify

Run `go test -cover ./...` and `go vet ./...`. An independent Floyd–Warshall oracle checks 4,096 combinations of endpoints, closures and step policies on the built-in map. See [routing](routing/plan.go) for the heap implementation and [cmd/wasm](cmd/wasm/main.go) for the browser bridge.

The [search benchmarks](docs/search.md) compare the first lookup and repeated lookups on 16 and 10,000 places. To exercise concurrent search and route planning with a supported C compiler, run `go test -race -count=3 ./...`.

The browser bridge exports `lgxSearch(name)` and `lgxPlan(requestJSON)`, both returning JSON strings. Its [Node tests](cmd/wasm/main_test.go) invoke the exported functions and compare their outputs to the Go graph in the same process.

```sh
GOOS=js GOARCH=wasm go test -exec="node test-runner.cjs" ./cmd/wasm
```

The server bootstrap adapts the official Go MCP SDK hello example. See [NOTICE](NOTICE) and the [upstream license](third_party/go-sdk.LICENSE). Original contributions use [Apache-2.0](LICENSE).
