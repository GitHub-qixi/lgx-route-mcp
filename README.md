# lgx-route-mcp

给 Agent 用的 Go 步行路由器。先用 `search_places` 查地点，再用 `plan_route` 算路。命令行、MCP 服务和浏览器使用同一份路网。

[在地图上试](https://github-qixi.github.io/lgx-route-studio/) · [工具协议](docs/usage.md) · [Windows x64](https://github.com/GitHub-qixi/lgx-route-mcp/releases/latest) · [English](README.en.md)

## 晴川桥封了，还能避开台阶吗？

在仓库根目录用 Go 1.26+ 运行。下载依赖后，查询在本机完成，无需模型密钥。

```sh
go run . -from station -to museum -step-free -closed sun-bridge -text
```

```text
避开台阶  1465 米 · 0 级台阶
南站 → 钟楼 → 柳堤公园 → 栖川大学 → 美术馆
封闭  sun-bridge
```

[不限制台阶](https://github-qixi.github.io/lgx-route-studio/#from=station&to=museum&mode=short)走 1,140 米，有 36 级台阶。[避开台阶](https://github-qixi.github.io/lgx-route-studio/#from=station&to=museum&mode=free)走 1,440 米，[再封晴川桥](https://github-qixi.github.io/lgx-route-studio/#from=station&to=museum&mode=free&closed=sun-bridge)多走 25 米。栖川是虚构城市，只按路段标记过滤台阶，不判断实际通行能力。

<details>
<summary>Windows 免编译运行和校园示例</summary>

在 [Releases](https://github.com/GitHub-qixi/lgx-route-mcp/releases/latest) 下载 Windows x64 压缩包，解压后在该目录打开 PowerShell。程序未签名，可核对发布页的 SHA-256。

```powershell
.\lgx-route-mcp.exe -search 公园 -text
.\lgx-route-mcp.exe -network .\examples\campus.json -from gate -to lab -step-free -text
```

第一条列出两个同名候选及 ID。第二条使用[校园路网](examples/campus.json)，从校门经咖啡馆到实验室，走 82 米。

</details>

## 接入 Agent

省略 `-text` 输出 JSON。不带查询参数时，程序启动 MCP 标准输入输出服务。将下面的命令名替换成已安装程序的路径。

```json
{ "mcpServers": { "qichuan": { "command": "lgx-route-mcp" } } }
```

- **重名时先确认。** 搜索「公园」会返回 `willow` 和 `park`。[看 Python 如何处理](https://github-qixi.github.io/lgx-route-studio/#trace)。
- **不可达时保留约束。** 到观景台必须走台阶。要求无台阶时，工具返回 `found: false`，不会偷偷放宽条件。

[算路实现](routing/plan.go) · [4,096 组对照测试](routing/plan_test.go) · [地名索引实测](docs/search.md) · [自定义路网与验证](docs/usage.md)

## 来源与许可

服务入口改编自 [MCP Go SDK 的 hello 示例](https://github.com/modelcontextprotocol/go-sdk/blob/940bcd1b4a9cd1354b2f33b93fe6f7b94b324e78/examples/server/hello/main.go)，保留了[上游许可](third_party/go-sdk.LICENSE)和[修改说明](NOTICE)。本项目新增的路网、算路代码、工具定义、命令行和测试采用 [Apache-2.0](LICENSE)。
