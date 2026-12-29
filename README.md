# EraOfArcanePlugins

奥术纪元官方插件集合。每种能力放在独立目录，可自行构建和部署。游戏主仓库维护 [HTTP 插件协议](https://github.com/Yifeeeeei/EraOfArcaneGame/tree/main/plugins)。

## ai-opponent

1.1.2 版兼容雷光战士的可选入场奖励。雷光气会按装备件数领取奖励，同时兼容旧版必选规则。九套对手的标识和预组保持不变，对应 ArcaneDecks 的 `536655b6` 版本。冒险关卡、新手教程和游戏规则由游戏主仓库维护。

进入 ai-opponent 目录，使用 Go 1.26.1 或更高版本。

```sh
go run .
go test ./...
go vet ./...
```

默认只监听 127.0.0.1:9123。启动游戏时使用 -plugins ../plugins/local.json。也可单独构建容器 `docker build -t official-ai:1.1.2 .`。只在隔离网络提供服务，容器内监听 9123。服务没有数据库或公网依赖。使用精确版本配置时，请将新的插件地址和版本一起切换，待原有对局结束再停止旧实例。

策略来自 [EraOfArcaneGame 68259ea](https://github.com/Yifeeeeei/EraOfArcaneGame/tree/68259eab020925df1f44c86177e1615296685a41/server/bot)。Go 模块锁定该提交的观测类型和测试引擎，首次构建需要访问 GitHub。游戏进程和插件之间只传输 HTTP JSON，无需共同检出源码。更新策略后检查 catalog.json、bot/profile.go、main.go 声明的版本和支持范围。内存状态由主机按席位回传，修改 Policy 字段时同步检查 bot/memory.go。

## 策略与验证

采用 [ArcaneCoach-open 的 4c420d04 版本](https://github.com/yutation/ArcaneCoach-open/tree/4c420d04f540468d26b5d1ecca915d7fb466d793)。方案来自 `advisor/plans/`，推理和评分参考 `_overlay/bot/`。分发时保留 [MIT 许可](ai-opponent/bot/coach/LICENSE)。

| 对手 | 上游数据 | 用途 |
| --- | --- | --- |
| 破晓光 | dawnlight.net.gz、zz_child、zz_life | 出牌和防御评分、伙伴顺序、保护人物，结合新版牌组重置破晓 |
| 快攻气 | storm.net.gz、storm.json、zz_storm | 出牌和防御评分，协调弃牌、雷霆兽和斯帕罗 |
| 大哥地 | bigearth.json、zz_earth | 复用腐蚀地的发育和重置策略，补充大型伙伴部署、技能替换和剩余费用分配 |
| 原火焚天 | brahma.json、zz_generic | 按起手、可见威胁、法术和卷轴安排留牌、学习和进攻 |
| 幻梦水、红月暗 | shield.json、moon.json | 仅对与上游构筑共有的牌采用前后期评分差值 |
| 快攻火、雷光气、腐蚀地 | 官方原有策略 | 沿用各自的组合，应用通用防御和连续攻击判断 |

服务嵌入两份自对弈权重，按人物与对手 ID 启用。`bot/coach/known-cards.txt` 仅包含公开方案的人物与卡牌编号。推理使用本席位可见的信息，无需读取对手的隐藏区域。当前版本采用快速决策，未启用上游多回合模拟、局面胜率估值或在线训练。

大哥地在原方案上加入两场实战胜局的学技偏好。将 16 次学技中所选的技能与当时元素总量足够的其他候选逐一比较，换技时再比较留下和换出的技能。前三回合得到 20 对样本，此后得到 70 对。两阶段分别拟合带单位 L2 正则的 Bradley–Terry 模型，系数乘 100 取整后保存在 `bot/big_earth.go`。发育不足时沿用前期评分，遇到火系人物时保留原来的防御优先级。原始对局和训练中间文件仅保存在本地。

在 `ai-opponent/` 维护策略时，请同步以下文件。

1. `bot/profile.go`、`catalog.json` 和 `bot/testdata/preconstructed-decks.json` 应对应同一版预组。保持 ID 稳定以保留战绩。`recipe` 对应预组目录 ID，游戏用它读取星级。`title` 可注明冠军等信息。
2. `go test ./...` 会检查目录与配方、上游推理结果、脱敏后的决策和席位记忆。修改权重后同时核对特征分桶、动作评分、公开牌表和防御判断。
3. 用 `go run ./cmd/bot-match --help` 查看自对弈参数。比较策略时固定对方策略、构筑和种子，交换先后手。分别记录胜负、未完赛和引擎拒绝次数。对局文件保存在被忽略的 agent-data 目录。
