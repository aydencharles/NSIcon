# Kubai Icons for MyGo · NSIcon 本地适配

基于 [Kubai Icons for MyGo](https://github.com/kubai087/kubai-icons/tree/packages/mygo/v0.40.0/packages/mygo) 的 Go 模块 `github.com/kubai087/kubai-icons/packages/mygo` v0.40.0。保留运行时、三种风格的完整图标定义、目录和测试，未引入示例程序、网站及生成工具。目标版本与 GUI 一致，为 MyGo v1.0.0-beta.19。模块路径不变，GUI 通过本地 `replace` 使用本目录。

## 用法

```go
import (
    "github.com/egoist/mygo/ui"
    "github.com/kubai087/kubai-icons/packages/mygo/line"
)

func folderButton() {
    hover := ui.NewSignal(false)
    ui.ButtonBase().Label("目录").OnHover(hover.Set).Children(func() {
        line.Folder().View(ui.Current(), line.Options{Size: 24, Hover: hover, Still: true})
        ui.Text("目录")
    })
}
```

单独使用图标时只需传入 `Size`。上例中 `Still` 关闭图标自身的指针检测，由父按钮的 `Hover` 信号控制播放。线性和双色图标还可通过 `Ink` 跟踪前景色，分层图标通过 `ActiveState` 跟踪开关状态。

## 适配范围

- [internal/flat/view.go](internal/flat/view.go) 为线性、双色图标的每个挂载实例持有独立的上游 Player。绘制时传入 MyGo 帧时间和减少动态效果偏好，播放器返回下一帧需求。静止时复用上次解析的 SVG。
- [kubai/kubai.go](kubai/kubai.go) 和 [kubai/color.go](kubai/color.go) 将分层图标迁移到新样式和绘制 API。悬停和开关的插值状态跟随实例生命周期，原始曲线、位图缓存和阴影算法保留。
- 编辑过的测试仅适配新版测试器和样式 API。图标生成文件、线性与双色的关键帧求值和路径算法沿用上游内容。NSIcon 的父按钮和颜色绑定测试见 [icons_test.go](../../cmd/nsicon-gui/icons_test.go)。

## 维护

可在本目录运行 `go test ./...` 与 `go test -race ./...`。上游额外的网页参考帧对照需要设置 `KUBAI_MOTION_REFERENCE`，常规测试不生成该参考集。升级时先尝试移除 GUI 中的本地替换并核对上游保留模式接口。如果仍需适配，用 `go mod download -json github.com/kubai087/kubai-icons/packages/mygo@v0.40.0` 取得原版路径，对照改动再更新。不要修改全局 Go 模块缓存。

代码与图标分别保留 [MIT 代码许可](LICENSE)、[图标许可](licenses/kubai-icons.txt)、[字体许可](licenses/go-fonts.txt) 和 [第三方声明](licenses/third-party-notices.txt)。分发可执行文件时需附带这些文件。
