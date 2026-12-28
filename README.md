# EraOfArcanePlugins

奥术纪元官方插件集合。每种能力放在独立目录，可自行构建和部署。游戏主仓库维护 [HTTP 插件协议](https://github.com/Yifeeeeei/EraOfArcaneGame/tree/feat/plugin-host/plugins)。

## ai-opponent

提供快攻火、雷光气、破晓光、幻梦水、腐蚀地、红月暗。沿用原有对手标识。冒险关卡、新手教程和游戏规则由主仓库维护。预组采用 ArcaneDecks 的 a55230c8 版本，测试目录随此版本固定。

进入 ai-opponent 目录，使用 Go 1.26.1 或更高版本。

```sh
go run .
go test ./...
go vet ./...
```

默认只监听 127.0.0.1:9123。启动游戏时使用 -plugins ../plugins/local.json。也可单独构建容器 `docker build -t official-ai:1.0.0 .`。只在隔离网络提供服务，容器内监听 9123。服务没有数据库或公网依赖。

策略来自 [EraOfArcaneGame 68259ea](https://github.com/Yifeeeeei/EraOfArcaneGame/tree/68259eab020925df1f44c86177e1615296685a41/server/bot)。Go 模块锁定该提交的观测类型和测试引擎，首次构建需要访问 GitHub。游戏进程和插件之间只传输 HTTP JSON，无需共同检出源码。更新策略后检查 catalog.json、bot/profile.go、main.go 声明的版本和支持范围。内存状态由主机按席位回传，修改 Policy 字段时同步检查 bot/memory.go。

本地自对弈工具位于 ai-opponent/cmd/bot-match。在 ai-opponent 目录运行 `go run ./cmd/bot-match --help`。运行结果留在被忽略的 agent-data 目录。
