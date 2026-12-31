# NS Game Icon Downloader 架构

目标是按 Title ID 保存任天堂 eShop CDN 上的原始 JPEG。主机 HOME 菜单中的图标可能与商店图不同。TitleDB 是社区整理的索引，缺少 ID 或图片地址的游戏无法通过这个来源采集。

## 实施顺序

1. 先做离线可测的 Go 核心和 CLI，跑通同步、检索、批量下载与失败重试。
2. 再用 MyGo 原生 UI 接入同一份 Go 核心，支持同步、浏览、搜索和单张下载。批量任务优先通过 CLI 操作。
3. 大批量任务的暂停队列和定时增量同步留待有需求时再做。

## 边界

```
cmd/nsicon       CLI  ─────┐
                           ├── internal/library ─── internal/catalog
cmd/nsicon-gui   MyGo UI ──┘   同步、本地文件、下载    解析、筛选、排序
```

两个入口都调用 library 的 Sync、Load、Save 和 catalog 的 Select。CLI 另外使用 Download 并发调度批次。核心通过 context 接收取消信号，通过返回值和回调提供状态。

根模块 nsicon 只用 Go 标准库。cmd/nsicon-gui 是独立的 Go 模块，使用 replace 引用根模块，单独固定 MyGo 和 Go 工具链版本。MyGo 原生窗口通过 ui.Signal 管理查询、地区、当前页和下载状态。同步与下载在后台 goroutine 执行，结果通过 ui.Context.Post 回到主线程。两个程序可独立运行，不需要本地 HTTP 服务。

## 数据流

- 从 blawar/titledb 的 `{地区}.{语言}.json` 流式读取，也可从本地目录导入。外层键是 nsuId，Title ID 取自记录的 `id`。只保留符合首代 Switch 基础应用 ID 格式、且有指定 CDN 原图链接的记录。该规则可能包含非游戏应用和试玩版。
- `catalog.json` 保存版本、同步时间、有序地区列表和记录。按地区和大写 Title ID 去重，区内取首个有效记录。跨区保留差异。查询先按地区或关键词过滤，再按地区优先级为每个 ID 选一条，最后按 ID 排序。
- 同步生成整份新快照，所有地区成功后用同目录临时文件原子替换旧索引。更换地区列表会改变索引范围，已下载图片仍保留。避免在同一目录同时执行多个同步任务。
- 下载只接受索引内的固定 HTTPS CDN 路径，禁止重定向到其他地址。限制并发、单图大小和像素数，超时或限流等临时故障有限重试。验证 JPEG 后按原字节写入 `icons/{地区}.{语言}/{TitleID}.jpg`，不缩放、不重新编码。
- 默认复用已验证的本地文件。源站更换同 ID 的图片时使用强制刷新。中断后可重跑，单项失败不影响其余下载，CLI 以非零状态报告部分失败。
- GUI 优先预览本地文件。其他预览由 MyGo netimage 按页从 CDN 加载，缓存和缩略图独立于原图目录。GUI 只在启动和自身同步完成时装载索引，CLI 在后台更新索引后需重新打开 GUI。

## 桌面界面

[组件分层和设计稿](design/README.md)记录了 MyGo 的样式、原子组件、组合组件、页面区块和状态管理。桌面端按地区与 ID 识别本地文件，允许同一个 ID 的多个地区版本同时出现在「已下载」中。

## 国际化

```text
cmd/nsicon ───────┬── internal/command ── internal/i18n ─┐
cmd/nsicon-gui ───┘                                      ├── internal/problem
                      internal/library ── internal/catalog ┘
```

- `internal/problem` 定义错误代码、参数和底层原因，支持 `errors.Is` 和 `errors.As`。索引和下载模块不读取界面语言，也不依赖翻译资源。HTTP 状态、文件路径和第三方错误详情保留原文。
- `internal/i18n` 将 [en.json](../internal/i18n/en.json) 和 [zh-CN.json](../internal/i18n/zh-CN.json) 编译进二进制。语言由调用方传入，同一进程中的多个调用可以独立渲染。缺少翻译时回退英文，未知地区显示原代码。
- `internal/command` 统一处理两个入口的语言参数和帮助信息。CLI 按每次调用选择语言，数据导出直接使用 TitleDB 记录。
- MyGo 负责桌面端的系统语言匹配和偏好保存。[language.go](../cmd/nsicon-gui/language.go) 把窗口语言绑定到文案，侧栏状态保存固定标识，状态提示保留事件和原始参数。切换语言无需重建视图、重新同步或重新执行下载。

新增文案时，在两个 JSON 中添加同名键，保持格式占位符的类型和顺序一致。业务错误使用 `problem.Code` 和对应的 `error.*` 键。新增语言时，注册资源与语言标签，补充 MyGo 语言选项和 macOS 的 `CFBundleLocalizations`，再运行 `make test`。
