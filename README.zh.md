<!-- README-I18N:START -->
[English](./README.md) | [Русский](./README.ru.md) | **中文**
<!-- README-I18N:END -->

# CodePic

[![Release](https://img.shields.io/github/v/release/rurewa/codepic-app?display_name=release)](https://github.com/rurewa/codepic-app/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Fyne](https://img.shields.io/badge/Fyne-2.8-blueviolet)](https://fyne.io/)
[![Platform](https://img.shields.io/badge/platform-linux%20%7C%20windows-lightgrey)]()

<p align="center">
  <img src="assets/icons/icon.png" alt="CodePic" width="128">
</p>

<p align="center">
  <strong>面向即时通讯和文档的本地代码截图工具。</strong><br>
  100% 本地运行 · 无遥测 · 无网络请求
</p>

> **v1.4.1 更新内容：** 两个 Linux 版本（X11 + Wayland），修复 ALT Linux 10 的 glibc 问题。[了解更多 →](https://github.com/rurewa/codepic-app/releases/tag/v1.4.1)

---

**CodePic** 将代码片段转换为精美的图片，并直接放入剪贴板 —— 可立即粘贴到 Telegram、Slack、Discord、文档或演示文稿中。灵感来自 [Codeshot](https://www.codeshot.app/)，但本项目免费、开源，支持 Linux 和 Windows，且您的代码永远不会离开您的电脑。

## 📸 截图

### 浅色主题
| 编辑器 | 预览 |
|:---:|:---:|
| ![编辑器，浅色主题](screenshots/1.png) | ![预览，浅色主题](screenshots/2.png) |

### 深色主题
| 编辑器 | 预览 |
|:---:|:---:|
| ![编辑器，深色主题](screenshots/dark_1.png) | ![预览，深色主题](screenshots/dark_2.png) |

## ✨ 功能特性

- 🔒 **100% 本地运行** —— 代码不会离开您的电脑，零网络请求。
- 🖥 **桌面菜单集成** —— 安装 `.deb`/`.rpm` 后，CodePic 会出现在应用程序菜单中（KDE、GNOME、Xfce）。Standard 和 CJK 版本拥有独立菜单项。
- 📑 **编辑器 / 预览标签页** —— 为代码和图片提供更多空间，尤其适合笔记本电脑。切换方式：`Ctrl+Tab` 或 `Alt+1` / `Alt+2`。
- 🌍 **三种界面语言** —— English、Русский、简体中文。根据系统自动检测，可实时切换，选择会被保存。
- 🎨 **15+ 种语法高亮主题** —— Dracula、Monokai、Nord、Solarized、GitHub 等（基于 Chroma）。
- 🧠 **自动语言检测** —— 支持 16+ 种常用语言，包括 Go、Python、Rust、TypeScript、SQL 和 Bash。
- 🎛 **灵活的样式设置** —— 内边距、圆角、字体大小、行号、阴影、渐变和透明背景。
- 📋 **一键复制** —— 生成的 PNG 直接进入剪贴板。
- 💾 **预设** —— 保存和加载「主题 + 样式」的组合。
- 📦 **两个 Linux 版本** —— X11（glibc 2.31+，适用于 ALT Linux 10、Ubuntu 20.04+、Debian 11+）和 Wayland-enabled（glibc 2.35+，在现代发行版上原生支持 Wayland）。CLI 完全静态，不依赖 glibc。
- 🌐 **跨平台** —— Linux 和 Windows，提供 GUI 和 CLI。

## ⚠️ 已知限制

- **不支持 Emoji**（两个版本均不支持）。等宽代码字体不包含 Emoji 字形，渲染引擎（`golang.org/x/image/font/opentype`）也不支持彩色 Emoji（`COLR`/`CPAL`）。符号 `⚠`（不带变体选择符）会渲染为黑白字形；🚀、✅ 等则完全不会渲染。
  **变通方法：** 使用文本标记 —— 用 `[START]`、`[OK]`、`[WARN]`、`[BUG]` 替代 🚀、✅、⚠️、🐛。它们能正确渲染，外观整洁。
- **连字（Ligatures）**（`!=` → `≠`、`->` → `→`）不会被自动应用：`opentype` 不支持 OpenType 连字特性。已在路线图中。
- **Linux 后端** —— X11 版本在 Wayland 会话中通过 XWayland 运行（大多数情况下对用户透明）。无 XWayland 的纯 Wayland 合成器（例如 Sway 设置 `xwayland disable`）需要 Wayland 版本。

## 📦 两个版本

| | Standard | CJK |
| :--- | :--- | :--- |
| 拉丁字母 | ✅ | ✅ |
| 西里尔字母 | ✅ | ✅ |
| 希腊字母 | ✅ | ✅ |
| 中文（简体） | ❌ | ✅ |
| 日文 | ❌ | ✅ |
| 韩文 | ❌ | ✅ |
| 大小 | ~15–20 MB | ~35–40 MB |
| 文件后缀 | `codepic-...` | `codepic-...-cjk` |

**Standard** —— 适用于大多数用户。**CJK** —— 如果您的项目中有中文、日文或韩文注释。

两个版本可以并行安装 —— 包名和二进制文件名不同（`codepic` / `codepic-cjk`）。安装 `.deb`/`.rpm` 后，各自作为独立菜单项出现在桌面应用程序菜单中。

## 📦 安装

从[发布页面](https://github.com/rurewa/codepic-app/releases)下载您需要的文件。CJK 版本的文件带有 `-cjk` 后缀（例如 `codepic-linux-amd64-cjk.deb`）。

### Debian / Ubuntu / Mint

```bash
# Standard
sudo apt install ./codepic-linux-amd64.deb
# CJK
sudo apt install ./codepic-linux-amd64-cjk.deb
```

### Fedora / RHEL / openSUSE / ALT Linux

```bash
# Standard
sudo dnf install ./codepic-linux-amd64.rpm
# 或
sudo rpm -i ./codepic-linux-amd64.rpm

# CJK
sudo dnf install ./codepic-linux-amd64-cjk.rpm
```

> **注意：** `.deb` 和 `.rpm` 包**仅提供 X11 版本** —— 可通过 XWayland 在所有发行版上运行。Wayland-enabled 版本仅提供普通二进制文件。

### 任意 Linux 发行版，无需安装

**X11 版本**（默认，适用于 2020 年以来的所有发行版，glibc 2.31+）：

```bash
chmod +x codepic-linux-amd64
./codepic-linux-amd64
```

**Wayland 版本**（原生 Wayland，仅现代发行版，glibc 2.35+）：

```bash
chmod +x codepic-linux-amd64-wayland
./codepic-linux-amd64-wayland
```

> 不确定选哪个？使用 **X11 版本** —— 它适用于任何地方，包括通过 XWayland 在 Wayland 会话中运行。

> **Wayland**：复制到剪贴板需要 `wl-clipboard`。
> 安装方法：`sudo apt install wl-clipboard`（Debian/Ubuntu）、`sudo pacman -S wl-clipboard`（Arch）、`sudo dnf install wl-clipboard`（Fedora/ALT）。

### Windows

下载 `codepic-windows-amd64.zip`（或 `codepic-windows-amd64-cjk.zip`），解压后运行 `codepic.exe`。

> ⚠️ 代码未签名，首次启动时 SmartScreen 可能会弹出警告 —— 点击「更多信息」→「仍要运行」。

## 🖥 GUI 使用方法

1. 界面有两个标签页：**编辑器**（在此粘贴代码）和**预览**（生成的图片）。切换方式：点击标签页、`Ctrl+Tab` 或 `Alt+1`/`Alt+2`。
2. 选择编程语言（默认为「自动」）和主题。
3. 在右侧面板调整样式：内边距、字体、圆角、行号、阴影、渐变、透明度。
4. 点击 **「复制」** —— 图片已进入剪贴板。
5. 或点击 **「保存…」** —— 将 PNG 保存到文件。
6. 界面语言在右侧面板 →「设置」→「界面语言」中选择。默认根据环境变量（`LANG`、`LC_ALL`、`LANGUAGE`）自动检测。

设置和最后加载的预设保存在：

- **Linux**：`~/.config/codepic/config.json`
- **Windows**：`%AppData%\codepic\config.json`

## ⌨️ CLI 使用方法（`codepic-cli`）

CLI 版本是同一个引擎，但没有图形界面。它可以在终端、SSH 会话、CI 和 TTY 容器中运行。非常适合用于脚本、生成文档图片以及在开发过程中测试核心功能。

### 安装

`codepic-cli` 在发布版中作为单独文件提供：

- **Linux Standard**：`codepic-cli-linux-amd64`（静态，无依赖）。
- **Linux CJK**：`codepic-cli-linux-amd64-cjk`。
- **Windows Standard**：`codepic-cli-windows-amd64.exe`。
- **Windows CJK**：`codepic-cli-windows-amd64-cjk.exe`。

```bash
# Linux：重命名以方便使用
chmod +x codepic-cli-linux-amd64
mv codepic-cli-linux-amd64 codepic-cli

# Windows：重命名为 codepic-cli.exe
```

建议将 `codepic-cli` 放入 `$PATH`。

### 基本示例

```bash
# 使用内置示例代码，默认样式 → out.png
./codepic-cli

# 使用真实文件 + 指定主题
./codepic-cli --theme nord cmd/codepic/main.go

# 自定义输出文件名
./codepic-cli --out result.png --theme dracula internal/render/render.go

# 明确指定语言（当自动检测失败时）
./codepic-cli --lang go --theme monokai main.go

# 直接复制到剪贴板（同时保存 PNG）
./codepic-cli --copy --theme gruvbox main.go
```

### 预设

```bash
# 将当前样式保存为预设
./codepic-cli --theme monokai --save-preset my-mk
# → preset "my-mk" saved (~/.config/codepic/config.json)

# 列出已保存的预设
./codepic-cli --list-presets
# → my-mk

# 加载预设并生成图片
./codepic-cli --preset my-mk --out mk.png

# 删除 —— 通过编辑 config.json 或使用 GUI（CLI 暂无 --remove-preset）
```

### 查看可用主题

```bash
./codepic-cli --list-themes
# dracula          Dracula
# emacs            Emacs
# github           GitHub Light
# gruvbox          Gruvbox Dark
# monokai          Monokai
# nord             Nord
# solarized-dark   Solarized Dark
# ...
```

### 所有参数

| 参数 | 默认值 | 描述 |
| :--- | :--- | :--- |
| `--out FILE` | `out.png` | 输出 PNG 路径 |
| `--lang LANG` | `auto` | 语言（`auto`、`go`、`python` 等） |
| `--theme ID` | 来自配置 | 主题 ID（`dracula`、`nord` 等） |
| `--preset NAME` | — | 从预设加载样式 |
| `--save-preset NAME` | — | 将当前样式保存为预设 |
| `--list-presets` | — | 列出预设并退出 |
| `--list-themes` | — | 列出主题并退出 |
| `--copy` | `false` | 将 PNG 复制到剪贴板 |
| `--help` | — | 显示帮助 |

### CLI 中的剪贴板

- **Linux + X11**：开箱即用。
- **Linux + Wayland**：需要 `wl-clipboard`（`wl-copy` 命令）。如果没有，CLI 不会崩溃 —— 会打印 `warning: clipboard unavailable`，但 PNG 仍会保存。
- **Windows**：开箱即用。
- **无图形界面的 TTY**：`--copy` 会打印警告，但 PNG 仍会保存。

```bash
# 检查会话类型
echo $XDG_SESSION_TYPE   # → x11、wayland 或 tty

# 为 Wayland 安装 wl-clipboard
sudo apt install wl-clipboard
```

### 验证 CLI 是静态链接的

```bash
ldd ./codepic-cli
# → not a dynamic executable
```

这意味着该二进制文件不依赖 glibc，可在任何 Linux 发行版上运行。

## 🛠 从源码构建

**要求：** Go 1.26+；对于 GUI 还需要 Fyne 系统库（X11/OpenGL，在 Debian/Ubuntu 上为 `libgl1-mesa-dev`、`xorg-dev`）。

```bash
git clone https://github.com/rurewa/codepic-app.git
cd codepic-app

# CLI（无需 CGO，快速）—— 两个版本通用
CGO_ENABLED=0 go build -o codepic-cli ./cmd/codepic-cli
CGO_ENABLED=0 go build -tags=cjk -o codepic-cli-cjk ./cmd/codepic-cli

# GUI Standard（需要 CGO 和系统库）
go build -o codepic ./cmd/codepic

# GUI CJK（内置 JetBrains Maple Mono 字体）
go build -tags=cjk -o codepic-cjk ./cmd/codepic
```

### 发布构建（Linux）

Linux 二进制文件在 Docker 容器中构建，以控制所需的 glibc 版本。

**X11 版本**（默认，glibc 2.31+，兼容 ALT Linux 10、Ubuntu 20.04+）：

```bash
docker run --rm -v "$PWD":/app -w /app -e HOME=/tmp ubuntu:20.04 sh -c '
  apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y \
    gcc libgl1-mesa-dev xorg-dev libxkbcommon-dev ca-certificates curl
  curl -fsSL https://go.dev/dl/go1.24.0.linux-amd64.tar.gz | tar -C /usr/local -xz
  export PATH="/usr/local/go/bin:$PATH"
  CGO_ENABLED=1 go build -tags="x11" -ldflags="-s -w" -o codepic-linux-amd64 ./cmd/codepic
'
```

**Wayland 版本**（原生 Wayland + X11，glibc 2.35+，适用于现代发行版）：

```bash
docker run --rm -v "$PWD":/app -w /app -e HOME=/tmp ubuntu:22.04 sh -c '
  apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y \
    gcc libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev wayland-protocols ca-certificates curl
  curl -fsSL https://go.dev/dl/go1.24.0.linux-amd64.tar.gz | tar -C /usr/local -xz
  export PATH="/usr/local/go/bin:$PATH"
  CGO_ENABLED=1 go build -ldflags="-s -w" -o codepic-linux-amd64-wayland ./cmd/codepic
'
```

### 发布构建（Windows）

Windows GUI 使用 `fyne-cross` 和 mingw —— 不涉及 glibc：

```bash
fyne-cross windows \
  -arch=amd64 \
  -icon assets/icons/icon.png \
  -app-id io.github.rurewa.codepic \
  -name codepic \
  -ldflags=-s -ldflags=-w \
  ./cmd/codepic
```

> **关于 `-ldflags`：** 该参数需要传递两次（`-ldflags=-s -ldflags=-w`），因为 `fyne-cross` 对带引号的字符串 `"-s -w"` 解析不稳定。仅适用于 Windows 构建 —— Linux 使用普通的 `go build`。

### 图标

图标由 `tools/genicon.py` 脚本生成（需要 Pillow）：

```bash
python3 tools/genicon.py
# → assets/icons/icon.png, icon.ico, hicolor/*.png
```

## ✅ 已测试平台

- **ALT Linux 10**（glibc 2.32）：X11 版本 —— 普通二进制文件和 `.rpm`。这是原始的 `GLIBC_2.34 not found` 问题，已在 v1.4.1 中修复。
- **ALT Linux 11**（glibc 2.38，KDE Plasma，Wayland）：X11 版本（通过 XWayland）和 Wayland 版本（原生）。`.rpm` 安装、桌面菜单项、Standard 和 CJK 两个版本。
- **Linux（任意发行版）**：静态 CLI 二进制文件，不依赖 glibc。
- **Windows 10/11**：解压 `.zip` 并运行（首次启动时会出现 SmartScreen 警告）。

> 在您的发行版上发现问题？[提交 Issue](https://github.com/rurewa/codepic-app/issues) —— 来自真实系统的报告最有价值。

## 📄 许可证

本项目采用 **MIT** 许可证发布。详见 [LICENSE](LICENSE)。

## 🙏 致谢

- [Fyne](https://fyne.io/) —— Go 的跨平台 GUI 框架。
- [Chroma](https://github.com/alecthomas/chroma) —— 支持 200+ 语言的语法高亮。
- [fyne-cross](https://github.com/fyne-io/fyne-cross) —— Windows 交叉编译。
- [nFPM](https://nfpm.goreleaser.com/) —— 构建 `.deb` 和 `.rpm` 包。
- [JetBrains Maple Mono](https://github.com/SpaceTimee/Fusion-JetBrainsMapleMono) —— CJK 版本的字体。
- [Codeshot](https://www.codeshot.app/) —— 灵感和 UX 参考。
- AI 助手 **DeepSeek AI** 和 **Qwen3.8-Max** —— 开发协助。

## 🗺 路线图

### 已完成
- [x] v1.0.0 —— 首个版本（Linux 静态 musl、Windows）
- [x] CI/CD：GitHub Actions + `fyne-cross`、`.deb`、`.rpm`
- [x] 样式预设
- [x] 保存最后的样式、语言和预设
- [x] 透明背景
- [x] v1.2.0 —— 编辑器/预览标签页、CJK 版本、i18n（EN/RU/ZH）
- [x] 三语 README（EN/RU/ZH），带语言切换器
- [x] v1.3.0 —— 保存窗口大小、浅色主题修复
- [x] 多语言发布说明（`docs/release-notes/<tag>/{en,ru,zh}.md`）
- [x] v1.3.1 —— 修复发布流程中缺失的 Windows GUI 归档
- [x] v1.4.0 —— `.deb`/`.rpm` 中的 `.desktop` 文件，桌面菜单集成，plain Linux binary
- [x] v1.4.1 —— 两个 Linux 版本（X11 + Wayland），修复 ALT Linux 10 的 glibc 问题

### 计划中
- [ ] AppImage *（基础设施已就绪）*
- [ ] CLI 中的 `--remove-preset` *（快速）*
- [ ] 包含两个二进制文件（X11 + Wayland）和会话自动检测包装器的组合 `.deb`/`.rpm` *（如有需求）*
- [ ] 背景和渐变的颜色选择器 *（中等）*
- [ ] 连字（`!=` → `≠`、`->` → `→`）*（大型任务：`go-text/typesetting`）*
- [ ] 编辑器中的语法高亮（`TextGrid`）*（大型任务）*
- [ ] 通过 Noto Emoji 实现的灰度 Emoji 回退 *（如有需求）*

## 📚 文档

- [CHANGELOG.md](CHANGELOG.md) — 完整变更历史
- [README.md](README.md) — English
- [README.ru.md](README.ru.md) — Русский

---

有想法或发现了 bug？请提交 [Issue](https://github.com/rurewa/codepic-app/issues) 或发送 Pull Request。