# “公园”怎么查才不会丢掉一个候选？

在栖川查 `公园` 会得到柳堤公园和滨江公园，查 `park` 却只得到滨江公园。两个地点的别名分别是 `willow park` 和 `river park`，但 `park` 正好是滨江公园的 ID。精确 ID 的优先级高于名称、别名和子串。

这个差异会影响 Agent 的下一步。查到两个候选时要追问，查到一个明确的地点就可以继续算路。[在地图上试一次](https://github-qixi.github.io/lgx-route-studio/#ask)或用命令行对照。

```sh
go run . -search 公园
go run . -search park
```

## 把重复劳动留在第一次查找

v0.2.0 每次都逐个处理地点的名称和别名。v0.2.1 在[第一次非空查找](../routing/search.go)时用 `sync.OnceValue` 建索引。只算路、导出路网或列出所有地点时不建索引。

1. 先保留所有 ID，再处理名称和别名。一个词对应多个地点时，按路网原顺序存储位置，同一地点只出现一次。
2. 精确查询没命中，才从已转成小写的词中查子串。子串和未命中查询仍需要扫描，避免预先存下所有可能的片段。
3. 组装返回值时复制别名切片。调用方改动一个结果，不会影响另一个请求。

有个容易忽略的细节。多个唯一标签可以共用同一个位置。用 `positions[i:i+1:i+1]` 把切片容量限制为 1，这样遇到同名地点需要追加时，Go 会分配新空间，避免覆盖相邻位置。[对应的测试](../routing/search_test.go)还用独立的逐级扫描实现核对每个词的连续片段，并让 24 个 goroutine 并发执行查找、修改结果和算路。

## 值不值得建索引？

取同一台机器上每组 5 次运行的中位数。前四行在同一张已预热的图上重复调用 `Search`，最后两行每次从内存里的 JSON 重新加载图。每个单元格为单次操作耗时。

| 操作 | 栖川 16 点，旧版 | 栖川 16 点，新版 | 合成 10,000 点，旧版 | 合成 10,000 点，新版 |
| --- | ---: | ---: | ---: | ---: |
| ID | 2.40 µs | 69.9 ns | 2.21 ms | 99.1 ns |
| 完整别名 | 2.57 µs | 103 ns | 2.04 ms | 136 ns |
| 片段 | 2.91 µs | 560 ns | 2.20 ms | 262 µs |
| 查无此地 | 2.55 µs | 308 ns | 2.06 ms | 178 µs |
| 加载并查一次 ID | 78.7 µs | 83.1 µs | 13.70 ms | 15.61 ms |
| 只加载 | 74.5 µs | 78.1 µs | 11.39 ms | 11.34 ms |

对常驻 MCP 进程，多次查找可以复用索引。对只查一次就退出的命令，这批合成数据上的加载加首查慢了约 1.91 ms，累计分配量由 10,298,590 增至 13,781,360 B/op。重复按 ID 查找的累计分配量则从 960,112 降至 112 B/op。B/op 指单次操作期间累计分配的字节数，不能据此推出进程的常驻内存。

合成数据只有 10,000 个地点，每个包含 ID、名称和两个别名，没有道路。查询词分别是 `p09999`、`Station 09999`、`0999` 和 `No match`。这是 Go 函数的微基准，未计入进程启动、MCP 传输、模型或页面渲染，也无法代表真实城市的查询分布。

## 复现

[120 条原始测量](search-bench.csv)来自 Windows amd64、Intel i5-12400F、Go 1.27.3、`CGO_ENABLED=0`。在 v0.2.1 的仓库根目录运行以下命令即可复测。对照组使用独立的 v0.2.0 源码目录，只复制新版的 `routing/search_test.go`，两边执行相同命令。

```sh
go test -run='^$' -bench='^BenchmarkSearch$' -benchmem -benchtime=200ms -cpu=1 -count=5 ./routing
```

所有结果会随硬件、运行时和负载变化。并发正确性另用 `go test -race -count=3 ./...` 检查，需要支持 Go 竞态检测的 C 编译器，计时不启用竞态检测。

**English summary.** Exact IDs win over names and aliases. Tied matches stay in source order. A graph builds its index once, on the first nonempty search. Across five runs on 10,000 synthetic places, median warm ID lookup fell from 2.21 ms to 99.1 ns, while loading a fresh graph and searching once took 15.61 ms instead of 13.70 ms. The [raw samples](search-bench.csv) measure Go calls only. No transport, model or browser time is included.
