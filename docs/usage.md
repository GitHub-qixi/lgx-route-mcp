# 工具协议与路网

[回到首页](../README.md) · [查找性能](search.md) · [浏览器地图](https://github-qixi.github.io/lgx-route-studio/)

## 连接 MCP 客户端

已安装 [Python Agent](https://github.com/GitHub-qixi/lgx-route-agent/releases/tag/v0.4.0) 时，可以从解压目录运行下面的示例。`--choose willow` 指定柳堤公园，`--map-link` 生成一条可在地图上打开的路线链接。

```powershell
$env:LGX_ROUTE_MCP = (Resolve-Path .\lgx-route-mcp.exe).Path
lgx-route-agent "从公园到美术馆，避开台阶" --choose willow --map-link
```

不带查询参数启动时，进程在标准输入输出上等待 MCP 请求。客户端若无法从 PATH 找到程序，可将 `command` 改成绝对路径。

```json
{
  "mcpServers": {
    "qichuan": { "command": "lgx-route-mcp", "args": [] }
  }
}
```

- `search_places` 接收 `{"query":"公园"}`，按 ID、名称或别名、子串的顺序匹配。查询“公园”会返回柳堤公园和滨江公园，调用方应先让用户确认。
- `plan_route` 接收 `{"from":"station","to":"museum","stepFree":true,"closed":[]}`，还可用 `via` 指定一个途经点。两种工具均只读。

```json
{
  "network": "qichuan-v1",
  "found": true,
  "meters": 1440,
  "stairs": 0,
  "stops": ["station", "garden", "park", "books", "museum"],
  "segments": ["south", "sun-bridge", "avenue", "gallery"]
}
```

未知地点和路段会触发工具错误。合法请求若无法到达，返回 `found: false` 和两个空数组，不保留半程结果，也不会自动放宽条件。

## 换一张地图

用 `-network examples/campus.json` 载入[小型校园示例](../examples/campus.json)。要接入自己的数据，参考[栖川路网](../routing/qichuan.json)。地点和路段各自使用唯一 ID，路段默认双向，`oneWay` 可设为 `true`。`meters` 是正整数，`stairs` 是台阶数。`x`、`y`、`shape` 是示意图坐标，距离只从 `meters` 读取。

```sh
go run . -network examples/campus.json -from gate -to lab -step-free
```

## 设计与测试

[算路核心](../routing/plan.go)用最小堆执行 Dijkstra。先排除封闭路段及禁止的台阶，再按距离和台阶数排序。同等代价使用固定的地点及边顺序。途经点把问题拆成两段，任何一段不可达就结束。查询状态不写回图，多个请求可共享同一份路网。

[地名查找](search.md)解释了为什么 `公园` 返回两个候选，而 `park` 只返回一个，也记录了 16 个和 10,000 个地点上建索引与复用索引的时间、内存分配及原始数据。

[独立测试](../routing/plan_test.go)用 Floyd–Warshall 对照 16 × 16 个起终点、8 种封桥组合和 2 种台阶策略，共 4,096 个场景。测试还逐段检查方向、距离、台阶总数和途经点。

```sh
go test -cover ./...
go vet ./...
go test -bench=Plan ./routing
go test -race -count=3 ./...  # 需要支持竞态检测的 C 编译器
```

[浏览器入口](../cmd/wasm/main.go)只引入算路核心。`lgxSearch("公园")` 返回含两个候选地点的 JSON 字符串。确认地点后，`lgxPlan` 接收序列化的路线请求。两个函数都复用 MCP 工具使用的路网和算法，浏览器无需启动 Go 进程。

构建时将 `GOOS` 设为 `js`、`GOARCH` 设为 `wasm`，执行 `go build -o router.wasm ./cmd/wasm`。配套的 [TypeScript 应用](https://github.com/GitHub-qixi/lgx-route-studio)会自动完成这一步。安装 Node.js 后，可在 Bash 中运行以下命令，单独验证两个 WebAssembly 导出函数。

```sh
GOOS=js GOARCH=wasm go test -exec="node test-runner.cjs" ./cmd/wasm
```

## 安装到 PATH

用 Go 1.26+ 安装，确认 Go 的可执行目录在 PATH 中。

```sh
go install github.com/GitHub-qixi/lgx-route-mcp@v0.3.0
lgx-route-mcp -version
lgx-route-mcp -dump
```

`-text` 仅适用于地点查找和路线查询。默认 JSON 中保留地点和路段 ID。文本视图会将名称中的不可打印字符换成空格，路径较长时每五个地点换行。自定义路网有同名地点时，请用 JSON 核对 ID。
