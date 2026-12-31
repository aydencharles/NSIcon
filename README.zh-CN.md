<h1 align="center">
  <img src="cmd/nsicon-gui/assets/nsicon.svg" width="64" height="64" alt=""><br>
  NSIcon
</h1>

<p align="center">
  按游戏名称或 Title ID 查找 Nintendo Switch 游戏，从任天堂 CDN 下载 eShop 图标原图。
</p>

<p align="center">
  <a href="README.md">English</a> · <strong>简体中文</strong>
</p>

<p align="center">
  <a href="#快速开始">快速开始</a> ·
  <a href="#界面语言">界面语言</a> ·
  <a href="#桌面端">桌面端</a> ·
  <a href="#命令行">命令行</a> ·
  <a href="#文件存储">文件存储</a> ·
  <a href="#开发">开发</a>
</p>

![NSIcon 图标库，展示游戏封面、Title ID、地区标签和下载按钮](docs/screenshots/library.png)

用**原生桌面端**浏览和批量下载图标，或用 **Go 命令行工具**导出 Title ID、批量下载原图。两者共用一份由 [TitleDB](https://github.com/blawar/titledb) 地区数据生成的本地索引。

- **保留原图**。校验来自 `img-eshop.cdn.nintendo.net` 的 JPEG 后直接保存，不缩放、不重新编码。
- **按地区分开保存**。同一 Title ID 的港区、美区等版本可以共存，方便对比不同地区的封面。
- **中断后可重跑**。自动跳过完好的文件，只补下载缺失或损坏的图片。

## 快速开始

克隆仓库后，在项目根目录执行下方命令。桌面端和命令行可以单独构建，任选其一即可。

```sh
git clone https://github.com/aydencharles/NSIcon.git
cd NSIcon
```

| 使用方式 | 环境要求 | 构建 | 运行 |
| --- | --- | --- | --- |
| 桌面端 | Go 1.27.3+ | `make gui` | `./bin/nsicon-gui -dir ./data` |
| 命令行 | Go 1.23+ | `make cli` | `./bin/nsicon sync -regions HK.zh,CN.zh,US.en` |

命令行使用的地区代码由市场和语言组成。示例依次优先选用港区（`HK.zh`）、国行（`CN.zh`）和美区（`US.en`）的图标。

> [!IMPORTANT]
> 每次同步成功后都会**替换整份索引**，已下载的原图会保留。请一次选好需要的所有地区。直接运行 `sync` 而不指定 `-regions` 时，只同步港区 `HK.zh`。

## 界面语言

点击桌面端侧栏底部的**设置 → 通用 → 语言**，选择**简体中文**、**English** 或**跟随系统**。切换后立即生效，应用会记住选择。只想临时切换时，可以在启动时指定 `-lang`。

```sh
./bin/nsicon -lang en list -h
./bin/nsicon list -lang zh-CN -h
./bin/nsicon-gui -lang en
```

两个入口都支持环境变量 `NSICON_LANG=en` 或 `NSICON_LANG=zh-CN`，命令行参数 `-lang` 优先。未指定时，CLI 依次读取 `LC_ALL`、`LC_MESSAGES` 和 `LANG`，无法匹配时使用英文。切换界面语言不会改变游戏名称、地区选图、JSON 或 TSV 导出内容。

## 桌面端

1. 首次打开时，在[欢迎面板](docs/screenshots/welcome.png)点击**选择地区**。可以沿用默认地区，也可以直接[点选地区卡片](docs/screenshots/welcome-regions.png)。多选时，用**优先显示**指定首选地区，再点击**开始同步**。
2. 同步完成后，点击**浏览图标**。以后想更改地区，点击工具栏的**同步索引**即可。
3. 在侧栏选择地区，搜索游戏名称或 Title ID，例如 `01007EF00011E000`。在 macOS 上可按 <kbd>⌘</kbd> + <kbd>F</kbd> 聚焦搜索框。
4. 点击**向下箭头**保存原图，点击**绿色对勾**定位本地文件。点击 Title ID 即可复制。

| 点选地区和优先显示的版本 | 对比同一 Title ID 的港区与美区原图 |
| :---: | :---: |
| [![同步索引弹窗，已选中港区、国行和美区](docs/screenshots/sync.png)](docs/screenshots/sync.png) | [![已下载的《塞尔达传说 旷野之息》港区和美区图标](docs/screenshots/regions.png)](docs/screenshots/regions.png) |

**全部图标**按 Title ID 去重。**已下载**只展示当前索引中能匹配到的本地图片，同一游戏的不同地区版本会分别显示。浏览尚未缓存的预览图需要联网。

### 索引状态

「设置」下方的卡片在同步时显示当前地区和进度，完成后显示距上次更新的时间。点击**索引已同步**可查看[索引详情](docs/screenshots/index.png)、管理地区或重新同步。

后台同步失败时，已有索引仍可使用。在弹窗中点击**重试**，即可按原来的地区和顺序重新同步。关闭弹窗后，也可以点击侧栏的**同步失败**重试。

| 在侧栏查看同步进度 | 在弹窗中重试 |
| :---: | :---: |
| [![侧栏显示正在同步第 2 个地区，共 3 个地区](docs/screenshots/sync-progress.png)](docs/screenshots/sync-progress.png) | [![同步失败弹窗提供取消和重试按钮](docs/screenshots/sync-error.png)](docs/screenshots/sync-error.png) |

### 多选下载

1. 点击工具栏的**多选**，逐个勾选游戏卡片，或点击**全选本页**。已保存和已排队的图标会自动跳过。
2. 翻页、搜索或切换地区时，已选图标会保留。可以同时选中同一游戏的不同地区版本。
3. 点击**下载所选**，图标会按勾选顺序加入下载中心。想重新挑选时，点击**清空选择**。按 <kbd>Esc</kbd> 可退出多选，不会开始下载。

[![多选模式下已勾选两张图标，已保存的图标显示为灰色](docs/screenshots/batch.png)](docs/screenshots/batch.png)

### 下载中心

点击游戏卡片的下载按钮，缩略图会飞向侧栏「设置」上方的**下载中心**。角标显示下载中和等待中的任务总数。可以连续添加多张图标，排队下载时仍可浏览图标库。

打开[下载中心](docs/screenshots/downloads.png)可以取消任务、重试失败的下载或定位原图。「清除已结束任务」只会移除本次使用期间已完成和已取消的记录，文件仍保留在磁盘上。

### 设置

点击侧栏底部的**设置**，或在 macOS 上按 <kbd>⌘</kbd> + <kbd>,</kbd>。修改后立即生效并自动保存。

- **通用**可切换语言，选择跟随系统、浅色或深色外观，也可以减少动态效果。
- **图标库**可选择每页显示 10、20 或 50 个图标，管理同步地区，打开下载目录。
- **关于**可重新查看使用引导，或前往 GitHub 项目页。

[![通用设置中的语言、外观和动效选项](docs/screenshots/settings.png)](docs/screenshots/settings.png)

<details>
<summary><strong>打包为 macOS 应用</strong></summary>

```sh
make mac
open bin/NSIcon.app
```

本地构建使用临时签名，未经过公证。`bin/` 下的应用与命令行共用项目的 `data/` 目录。将应用移到「应用程序」后，默认目录变为 `~/Library/Application Support/NSIcon/data`，原有文件不会自动迁移。

</details>

## 命令行

### 搜索并下载图标

完成首次同步后，先在美区搜索 `Zelda`，再分别下载《塞尔达传说 旷野之息》的美区和港区原图。命令选项写在 Title ID 之前，多个 ID 之间用空格分隔。

```sh
./bin/nsicon list -region US.en -query Zelda -limit 5
./bin/nsicon download -region US.en 01007EF00011E000
./bin/nsicon download -region HK.zh 01007EF00011E000
```

两次下载使用相同的 Title ID，`-region` 决定下载哪个地区的原图。省略该选项时，NSIcon 对每个 ID 按同步顺序选取首个符合条件的版本。想下载搜索结果中看到的那一版，请在 `download` 时指定对应地区。

### 导出 Title ID 和原图链接

```sh
./bin/nsicon list -limit 0 -json > titles.json
./bin/nsicon list -region US.en -query 01007EF00011E000 -json
```

`list` 默认最多输出 20 行，列依次为 Title ID、地区、名称和原图链接，以制表符分隔。第一条命令用 `-limit 0` 导出全部匹配项，每个 Title ID 对应一个 JSON 对象。第二条命令只查询美区的指定游戏，格式化后的结果如下。

```json
[
  {
    "id": "01007EF00011E000",
    "name": "The Legend of Zelda™: Breath of the Wild",
    "iconUrl": "https://img-eshop.cdn.nintendo.net/i/d3c210e61e8487200fc4c344987243a60257838187a69a6a81c42d7447d5d192.jpg",
    "region": "US.en"
  }
]
```

### 批量下载

先用 4 个并发任务试下载前 10 张图标。

```sh
./bin/nsicon download -all -limit 10 -jobs 4
```

> [!WARNING]
> `download -all` 省略 `-limit` 时会为每个匹配的 Title ID 下载一张原图，全量下载可能消耗数十 GB 的磁盘空间和流量。

| 需求 | 用法 |
| --- | --- |
| 保存各地区的全部版本 | 对每个已同步地区分别运行 `download -all -region HK.zh`，每次替换地区代码。 |
| 调整并发数 | `-jobs` 可设为 1 至 12，默认 4。 |
| 中断后继续下载 | 重跑同一命令即可。未完成的单张图片会从头下载。只要有下载失败，命令就会返回非零退出码。 |
| 刷新已有图片 | 给 `download` 加上 `-force`。 |
| 导入本地 TitleDB 文件 | 将 `HK.zh.json` 和 `US.en.json` 放在同一目录，运行 `sync -regions HK.zh,US.en -from /path/to/titledb`。 |

## 文件存储

命令行和桌面端可执行文件默认使用 `./data`。如需共用其他目录，请在每次运行时用 `-dir` 指定同一路径。通过命令行更新索引或下载图片后，请重启桌面端查看变化。

```text
data/
├── catalog.json
└── icons/
    ├── HK.zh/
    │   └── 01007EF00011E000.jpg
    └── US.en/
        └── 01007EF00011E000.jpg
```

<details>
<summary><strong>为什么搜不到某款游戏，或图标与主机上的不同？</strong></summary>

- 搜索支持输入部分名称或 Title ID，忽略英文大小写，不做简繁转换。游戏在各地区的译名可能不同，建议尝试用 Title ID 搜索。
- 索引只收录符合 `0100…000` 格式的 16 位十六进制基础应用 ID，且须有受支持的任天堂 CDN JPEG 链接。Switch 2 专用 ID 和缺少必要信息的记录会被过滤，结果中可能包含试玩版和非游戏应用。
- eShop 商店图与主机 HOME 菜单图标可能不同。

</details>

## 开发

命令行仅使用 Go 标准库。桌面端模块位于 [cmd/nsicon-gui](cmd/nsicon-gui)，使用 [MyGo](https://github.com/egoist/mygo) 和仓库内的 [Kubai Icons 适配版](third_party/kubai-mygo/README.md)。构建桌面端时请保留 `third_party/kubai-mygo` 目录。

```sh
make test
go test -race ./...
(cd cmd/nsicon-gui && go test -race ./...)
```

`make test` 对三个模块分别运行测试和 `go vet`。常规测试使用本地样本和模拟 HTTP 响应，无需连接任天堂 CDN。

[翻译资源](internal/i18n) · [架构说明](docs/architecture.md) · [界面组件与动效](docs/design/README.md)
