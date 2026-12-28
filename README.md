# lgx-route-mcp

一个给 Agent 用的 Go 步行算路服务。它在本地路网中查地点、绕过封路、排除台阶，支持 MCP 标准输入输出、命令行和 WebAssembly。

[在地图上试算](https://github-qixi.github.io/lgx-route-studio/) · [Python 调用示例](https://github.com/GitHub-qixi/lgx-route-agent) · [English](README.en.md)

## 避开 36 级台阶，要多走多远？

在示例城市栖川，从南站到美术馆有三座桥可选。下面是同一份路网在不同约束下的最短路。

| 条件 | 过桥 | 距离 | 台阶 |
| --- | --- | ---: | ---: |
| 不限 | 石阶桥 | 1,140 米 | 36 级 |
| 排除台阶 | 晴川桥 | 1,440 米 | 0 级 |
| 排除台阶，晴川桥封闭 | 柳堤桥 | 1,465 米 | 0 级 |

内置地图完全虚构。`stepFree` 只过滤标记了台阶的路段，不判断坡度、路宽和实际通行能力。

## 运行

**Windows x64** 可以直接解压[便携包](https://github.com/GitHub-qixi/lgx-route-mcp/releases/tag/v0.2.1)，在解压目录打开 PowerShell。程序未签名，发布页附有 SHA-256。第二条命令在校园示例中找到一条 82 米、没有台阶的路线。

```powershell
.\lgx-route-mcp.exe -version
.\lgx-route-mcp.exe -network .\examples\campus.json -from gate -to lab -step-free
```

**从源码运行** 使用 Go 1.26 或更高版本，在仓库根目录执行以下命令。下载依赖后，查询不需要网络或模型密钥。

```sh
go run . -search 南站
go run . -from station -to museum
go run . -from station -to museum -step-free
go run . -from station -to museum -step-free -closed sun-bridge
```

也可以直接安装。确保 Go 的可执行目录在 PATH 中。

```sh
go install github.com/GitHub-qixi/lgx-route-mcp@v0.2.1
lgx-route-mcp -version
lgx-route-mcp -dump
```

## 连接 MCP 客户端

已安装 [Python Agent](https://github.com/GitHub-qixi/lgx-route-agent/releases/tag/v0.3.0) 时，可以从解压目录运行下面的示例。`--choose willow` 指定柳堤公园，`--map-link` 生成一条可在地图上打开的路线链接。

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

用 `-network examples/campus.json` 载入[小型校园示例](examples/campus.json)。要接入自己的数据，参考[栖川路网](routing/qichuan.json)。地点和路段各自使用唯一 ID，路段默认双向，`oneWay` 可设为 `true`。`meters` 是正整数，`stairs` 是台阶数。`x`、`y`、`shape` 是示意图坐标，距离只从 `meters` 读取。

```sh
go run . -network examples/campus.json -from gate -to lab -step-free
```

## 设计与测试

[算路核心](routing/plan.go)用最小堆执行 Dijkstra。先排除封闭路段及禁止的台阶，再按距离和台阶数排序。同等代价使用固定的地点及边顺序。途经点把问题拆成两段，任何一段不可达就结束。查询状态不写回图，多个请求可共享同一份路网。

[地名查找](docs/search.md)解释了为什么 `公园` 返回两个候选，而 `park` 只返回一个，也记录了 16 个和 10,000 个地点上建索引与复用索引的时间、内存分配及原始数据。

[独立测试](routing/plan_test.go)用 Floyd–Warshall 对照 16 × 16 个起终点、8 种封桥组合和 2 种台阶策略，共 4,096 个场景。测试还逐段检查方向、距离、台阶总数和途经点。

```sh
go test -cover ./...
go vet ./...
go test -bench=Plan ./routing
go test -race -count=3 ./...  # 需要支持竞态检测的 C 编译器
```

[浏览器入口](cmd/wasm/main.go)只引入算路核心。`lgxSearch("公园")` 返回含两个候选地点的 JSON 字符串。确认地点后，`lgxPlan` 接收序列化的路线请求。两个函数都复用 MCP 工具使用的路网和算法，浏览器无需启动 Go 进程。

构建时将 `GOOS` 设为 `js`、`GOARCH` 设为 `wasm`，执行 `go build -o router.wasm ./cmd/wasm`。配套的 [TypeScript 应用](https://github.com/GitHub-qixi/lgx-route-studio)会自动完成这一步。安装 Node.js 后，可在 Bash 中运行以下命令，单独验证两个 WebAssembly 导出函数。

```sh
GOOS=js GOARCH=wasm go test -exec="node test-runner.cjs" ./cmd/wasm
```

## 来源与许可

服务入口改编自 [MCP Go SDK 的 hello 示例](https://github.com/modelcontextprotocol/go-sdk/blob/940bcd1b4a9cd1354b2f33b93fe6f7b94b324e78/examples/server/hello/main.go)，保留了[上游许可](third_party/go-sdk.LICENSE)和[修改说明](NOTICE)。本项目新增的路网、算路代码、工具定义、命令行和测试采用 [Apache-2.0](LICENSE)。
