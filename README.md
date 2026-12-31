# NS Game Icon Downloader

按 Title ID 检索、下载任天堂 eShop 的原始 JPEG。数据来自 [TitleDB](https://github.com/blawar/titledb) 的各地区索引，图片来自 `img-eshop.cdn.nintendo.net`。图标是 eShop 商店图，可能和主机 HOME 菜单图不同。实现细节见[架构说明](docs/architecture.md)。

## 快速开始

在项目根目录运行。CLI 只需 Go 1.23 或更高版本。

```sh
make cli
# 同步港区、国行和美区，顺序决定默认选图优先级
./bin/nsicon sync -regions HK.zh,CN.zh,US.en

# 搜索并导出
./bin/nsicon list -query 薩爾達
./bin/nsicon list -region US.en -query Zelda -json
./bin/nsicon list -limit 0 -json > titles.json

# 按 ID 下载。选项须放在 ID 之前
./bin/nsicon download 01007EF00011E000 0100E8C00F506000
./bin/nsicon download -region US.en 01007EF00011E000

# 先试下载前 10 项
./bin/nsicon download -all -limit 10 -jobs 4
```

- `sync` 默认只同步 `HK.zh`。每次成功同步会**替换整份索引**，已下载图片保留。可以使用 `-from /path/to/titledb` 从包含对应地区 JSON 的目录导入。
- `list` 默认最多 20 条，`-limit 0` 返回全部。输出列依次为 Title ID、地区、名称、原图链接。关键词匹配忽略英文大小写，不转换简繁。搜索结果显示匹配关键词的地区版本，下载该版本时请显式传 `-region`。
- `download -all` 每个 ID 下载一个版本。全量可能占用数十 GB 空间和流量。按区完整保存时，对每个已同步地区分别运行 `download -all -region HK.zh` 等命令。并发默认 4，可选 1 至 12。
- 重复运行会跳过可正常解码的 JPEG，损坏的图片自动重下。中断后可以重跑同一命令，未完成的单张图片从头下载。加 `-force` 可刷新已有原图。部分失败会返回非零退出码。
- 各命令均接受 `-dir`，默认使用当前目录下的 `data`。索引位于 `data/catalog.json`，原图示例为 `data/icons/HK.zh/01007EF00011E000.jpg`。
- 仅收录符合 `0100…000` 格式的 16 位基础应用 Title ID 和有效的指定 CDN JPEG 地址。缺失数据、其他图片域名和 Switch 2 专用 ID 会被过滤。索引中可能含试玩版和非游戏应用。

## MyGo 原生桌面端

使用 [MyGo](https://github.com/egoist/mygo) v1.0.0-beta.19 的原生 UI，构建需要 Go 1.27.3 或更高版本。启用 Go 工具链自动选择时可按模块要求下载。GUI 模块在 `cmd/nsicon-gui`。图标使用 [Kubai Icons v0.40.0 本地适配版](third_party/kubai-mygo/README.md)，构建时需保留 `third_party/kubai-mygo` 目录。

```sh
make gui
./bin/nsicon-gui -dir ./data

# macOS 本地打包与启动
make mac
open bin/NSIcon.app
```

双击 `bin/NSIcon.app` 也可启动。项目内的应用默认与 CLI 共用项目的 `data`。把应用移到「应用程序」后默认使用 `~/Library/Application Support/NSIcon/data`，原有文件不会自动迁移。本地构建只有临时签名，未做分发公证。

首次使用可点「同步索引」。从侧栏选择全部、已下载或单个地区，按 ⌘F 搜索游戏名称或 Title ID。每页显示 10 张预览，浏览未下载图片会使用网络。点击 Title ID 复制，点击向下箭头保存原图，点击绿色对勾定位本地文件。批量下载和强制刷新使用 CLI。

「全部图标」按 Title ID 去重。「已下载」显示当前索引内能匹配到的本地图片，不同地区版本分别计数。若从 CLI 更新了索引或下载了图片，请重启 GUI 刷新。详见[设计稿与组件说明](docs/design/README.md)。

## 验证

```sh
make test
go test -race ./...
(cd cmd/nsicon-gui && go test -race ./...)
```

`make test` 分别检查根模块、GUI 和 Kubai 适配模块。常规测试使用本地样本和模拟 HTTP 响应，不依赖实时 CDN。
