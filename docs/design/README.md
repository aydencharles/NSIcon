# NSIcon 原生界面

[图标库设计稿](library.png) · [首次使用设计稿](welcome.png) · [地区选择设计稿](regions.png) · [设置设计稿](settings.png) · [内置 imagegen 生成提示词](prompt.txt)

设计稿确定布局、间距和交互层次，示例游戏和编号只用于排版。MyGo 运行时使用 TitleDB 和本地目录的数据。窗口按钮由 macOS 绘制，测试渲染仅包含应用内容区。

## 组件分层

| 层次 | 源码 | 职责 |
| --- | --- | --- |
| 样式与图形 | [theme.go](../../cmd/nsicon-gui/theme.go) · [icons.go](../../cmd/nsicon-gui/icons.go) | 定义浅色和深色配色、尺寸、圆角、图标路径。 |
| 原子组件 | [atoms.go](../../cmd/nsicon-gui/atoms.go) | 图标、图标底板、选中标记、分割线、徽标、状态点、按钮和搜索框。 |
| 组合组件 | [molecules.go](../../cmd/nsicon-gui/molecules.go) | 品牌标记、引导步骤、地区卡片、侧栏选项、图标卡片与页码选择器。通过回调响应操作。 |
| 页面区块 | [sections.go](../../cmd/nsicon-gui/sections.go) · [preview.go](../../cmd/nsicon-gui/preview.go) | 侧栏、工具栏、网格、页脚、原图预览。 |
| 首次使用与同步 | [welcome.go](../../cmd/nsicon-gui/welcome.go) · [store_picker.go](../../cmd/nsicon-gui/store_picker.go) · [stores.go](../../cmd/nsicon-gui/stores.go) | 控制引导流程、地区多选、优先顺序和地区名称本地化。 |
| 页面 | [page.go](../../cmd/nsicon-gui/page.go) | 组合区块，管理搜索结果、空列表和翻页。 |
| 状态与操作 | [model.go](../../cmd/nsicon-gui/model.go) · [actions.go](../../cmd/nsicon-gui/actions.go) | 维护索引和下载状态，调用共享 Go 核心与桌面系统接口。 |

点击图标卡片的下载按钮后，页面将动作传给后台任务。任务完成后通过 MyGo 主线程更新对应地区的下载状态。已下载数量和按钮随状态变化更新。搜索和切换侧栏会回到第一页。

## 首次使用

没有索引的新资料库会自动显示[欢迎面板](../screenshots/welcome.png)。首次展示时会在资料库目录写入 `.welcome-seen`。选择「稍后再说」或按 Esc 后，可以从空白页重新打开引导。已有索引的资料库直接进入图标库。

首次引导和工具栏的「同步索引」共用[地区选择器](../screenshots/welcome-regions.png)。首次使用中文界面默认选中中国香港，英文界面默认选中美国。后续同步沿用已保存的地区及顺序。地区列表保存在本地，只有点击「开始同步」才会请求索引。同步失败会保留本次选择，可以直接重试。

在项目根目录执行以下命令，使用临时资料库离线渲染中英文引导。

```sh
cd cmd/nsicon-gui
NSICON_WELCOME_PREVIEW=../../bin/welcome go test -count=1 -run '^TestWelcomePreview$'
```

## 索引状态

[侧栏卡片与详情](../../cmd/nsicon-gui/index_card.go)复用图标底板、徽标、设置行、按钮和弹窗动效。卡片根据当前同步任务和上一次成功保存的索引显示状态。同步时图标循环旋转，切换地区只更新名称与计数。同步成功时图标通过弹簧过渡切换，相对时间每分钟更新。系统或应用开启「减少动态效果」后，图标保持静止。

在项目根目录执行以下命令可验证状态变化并录制演示。录制需要 ffmpeg、包含至少两个地区的本地索引和已保存的游戏图标。测试使用临时资料库模拟同步、失败和重试。

```sh
cd cmd/nsicon-gui
go test -count=1 -run 'Test(IndexCard|IndexFirstSync|IndexTileMotion|RelativeUpdate)$'
NSICON_INDEX_PREVIEW=../../bin/index-preview go test -count=1 -run '^TestIndexMotionPreview$'
```

## 下载中心

[下载中心](../../cmd/nsicon-gui/download_center.go)固定在侧栏的设置入口上方。[任务队列](../../cmd/nsicon-gui/downloads.go)按添加顺序逐个保存原图，按地区和 Title ID 防止重复排队。任务记录只存在于当前会话，退出后仍可从「已下载」查看已保存的图标。

[飞入动画](../../cmd/nsicon-gui/download_motion.go)使用 MyGo 的 Timeline，在独立的浮层中将缩略图从按钮中心沿弧线移动到侧栏图标。每个任务有独立的动画，文件提前保存、切换分页或滚动都不会截断动画。开启「减少动态效果」后直接更新角标。

以下命令从已有资料库中读取至少三个不同游戏的本地原图，在临时目录中模拟下载，使用 ffmpeg 导出无声视频。

```sh
cd cmd/nsicon-gui
NSICON_DOWNLOAD_PREVIEW=../../bin/download-preview go test -count=1 -run '^TestDownloadPreview$'
```

## 设置

[设置面板](../../cmd/nsicon-gui/settings.go)复用主侧栏的导航按钮和弹簧过渡，两个侧栏分别维护选中状态。三种[外观预览](../../cmd/nsicon-gui/appearance.go)由 MyGo 组件绘制。语言沿用 MyGo 的系统偏好，[其余设置](../../cmd/nsicon-gui/preferences.go)通过临时文件和重命名写入用户配置目录下的 `NSIcon/preferences.json`，不同资料库共用。默认跟随系统外观和动效，每页显示 10 个图标。

## 复查布局

在项目根目录执行下列命令。需要已有的本地索引，未缓存的封面预览会访问 CDN。

```sh
cd cmd/nsicon-gui
NSICON_PREVIEW_DIR=../../bin/previews go test -count=1 -run '^TestPreview$'
```

在 `bin/previews` 查看图标库、索引详情、同步弹窗、设置面板、已下载和紧凑窗口六张截图。默认窗口为 1200 × 800，最小窗口为 930 × 590。小窗口下内容区可以滚动，工具栏和分页位置固定。常规的 `make test` 会跳过联网渲染。

## 非线性动效

动画参数集中在 [motion.go](../../cmd/nsicon-gui/motion.go)。使用 [MyGo 的声明式过渡](https://github.com/egoist/mygo/blob/v1.0.0-beta.19/docs/ui/motion.md) 和 [Gallery 动画示例](https://github.com/egoist/mygo/blob/v1.0.0-beta.19/examples/gallery/motion.go) 中的元素匹配、弹簧和贝塞尔曲线。系统开启「减少动态效果」时，MyGo 直接更新位置和缩放，继续过渡颜色与透明度。

| 场景 | 实现 |
| --- | --- |
| 侧栏 | 选中背景用 `Transition.Match` 连接两行，弹簧参数为 340 ms、Bounce 0.09。跨分组使用实际布局坐标。 |
| 同步弹窗 | 以 94.5% 大小从下方 16 个逻辑像素处弹出，弹簧参数为 355 ms、Bounce 0.065。退出使用 155 ms 加速曲线，遮罩随面板透明度变化。 |
| 翻页和网格 | 页码高亮以 220 ms 滑动，网格以 235 ms 淡入并上移 9 个逻辑像素。输入搜索词时直接更新结果。 |
| 悬停和按压 | 图标由各自的 Kubai 原生轨迹驱动，卡片悬停时上浮。按钮按压、状态色和标题以 160 ms 缓动。 |

弹簧的时间是感知时长，曲线过渡使用固定时长。默认缓出曲线为 `cubic-bezier(.22, 1, .36, 1)`，退场曲线为 `cubic-bezier(.4, 0, .8, .45)`。

### 图标和原生动效

GUI 通过 [本地 Kubai 模块](../../third_party/kubai-mygo/README.md) 调用 `line.Icon.View`，保留品牌标记和 MyGo 搜索框。[图标组件](../../cmd/nsicon-gui/icons.go) 把整个父按钮的悬停状态和主题色传给图标。播放器只在运动时向 MyGo 请求下一帧。侧栏、弹窗、分页和按钮按压的过渡仍由 MyGo 控制。

### 验证与视频

```sh
cd cmd/nsicon-gui
go test -count=1 -run 'Test(Selection|Dialog|NativeIcon)Motion' -v
NSICON_ICON_VIDEO=../../bin/Kubai-motion.mp4 go test -count=1 -run '^TestKubaiPreview$'
NSICON_MOTION_VIDEO=../../bin/NSIcon-motion.mp4 go test -count=1 -run '^TestMotionPreview$'
```

测试覆盖侧栏的中间帧、快速改选、减少动态效果、弹窗退场和 9 种图标的独立播放。后两条命令使用 MyGo 测试时钟及 ffmpeg 导出无声的图标特写和应用预览。应用预览需要当前索引和网络预览图。视频仅包含应用内容区，不能用来测量设备的实时帧率。
