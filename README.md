# SwitchMon

用 Go + Fyne 开发的 macOS GUI 工具，提供左右两个显示器的输入源一键切换功能。

## 功能
- 左右两块“显示器”卡片（黑色深灰屏幕+黑色粗边框模拟外观）
- 左侧按钮列垂直居中，右侧对应备注列居中对齐
- 一键切换：HDMI1、HDMI2、DP、TYPE-C（点击立即执行）
- 显示器映射：
  - 左显示器（`-nameLike=envy`）：`DP=15`、`HDMI1=17`、`HDMI2=18`
  - 右显示器（`-nameLike=u32`）：`DP=15`、`HDMI1=17`、`HDMI2=18`、`TYPE-C/typec=25`
- 应用图标内嵌 + `.app` 打包使用指定 PNG 图标

## 构建与运行
- 正常构建（抑制重复库告警）：
  - `make build`
- 运行开发：
  - `make run`
- 经典链接器（老工具链兼容）：
  - `make build_classic`

## 打包与安装
- 打包 `.app`：
  - `make package`
- 复制到应用目录：
  - `sudo cp -R SwitchMon.app /Applications/`
- 使用图标：`/Users/weiwang/Projects/switchmon/assets/icon.png`

## 常见问题
- 链接器警告：`ld: warning: ignoring duplicate libraries: '-lobjc'`
  - 通过 `CGO_LDFLAGS="-Wl,-no_warn_duplicate_libraries"` 构建可抑制
  - 若不支持该参数，使用 `make build_classic`

## 代码位置
- 主窗口与布局：`main.go:67`
- 左右显示器卡片：`main.go:18`
- 备注规则：`main.go:87`
- 执行命令与参数：`main.go:108`
- 应用图标设置：`main.go:74`
- Makefile 构建与打包：`Makefile:17`

## 依赖
- Go 1.21+
- Fyne v2.6.x（`fyne.io/fyne/v2`）
- macOS（打包 `.app` 需要 `fyne` CLI）

## 许可证
- MIT
