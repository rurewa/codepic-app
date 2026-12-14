### 修复：静态 Linux 二进制文件
在 `v1.4.0` 中，Linux 二进制文件（`codepic-linux-amd64`、`codepic-linux-amd64-cjk`）以及 `.deb`/`.rpm` 包是动态链接到 **glibc 2.34** 的。在 glibc 较旧的发行版上 —— 尤其是 **ALT Linux 10**（glibc 2.32）—— CodePic 无法启动：

/lib64/libc.so.6: version `GLIBC_2.34' not found (required by codepic)

`v1.4.1` 修复了这个问题并更进一步：Linux 现在提供**两个版本**，覆盖完整的发行版范围。

## 应该下载哪个 Linux 版本？

| 版本 | 文件后缀 | glibc | 后端 | 适用于 |
| :--- | :--- | :--- | :--- | :--- |
| **X11（默认）** | *无* | 2.31+ | X11，在 Wayland 会话中通过 XWayland 运行 | ALT Linux 10/11、Ubuntu 20.04+、Debian 11+、RHEL 8+ |
| **Wayland-enabled** | `-wayland` | 2.35+ | 原生 Wayland + X11 回退 | 现代发行版：Ubuntu 22.04+、Debian 12+、Fedora 36+、ALT Sisyphus |

**如果不确定选哪个 —— 下载 X11 版本。** 它适用于 2020 年及以后的任何 Linux 发行版，包括 Wayland 会话（通过 XWayland，对用户透明）。

仅在以下情况下载 Wayland 版本：
- 您使用无 XWayland 的纯 Wayland 合成器（Sway、Hyprland 设置 `xwayland disable`）；
- 您需要原生 Wayland 分数缩放 / 每显示器 DPI；
- 您在现代发行版上并希望获得最佳原生体验。

## 包含内容

**X11 版本**（`.deb`、`.rpm`、普通二进制文件和 CLI）：
- `codepic-linux-amd64` / `codepic-linux-amd64-cjk` —— 普通二进制文件
- `codepic-linux-amd64.deb` / `.rpm` —— 包含桌面菜单集成和 8 种图标尺寸的包
- `codepic-cli-linux-amd64` / `-cjk` —— CLI（与后端无关，可在任何地方运行）

**Wayland-enabled 版本**（仅普通二进制文件）：
- `codepic-linux-amd64-wayland` / `codepic-linux-amd64-wayland-cjk`

**Windows**（不变）：
- `codepic-windows-amd64.zip` / `.exe` 及 CJK 变体

## 底层变更
- Linux X11 版本在 Ubuntu 20.04 上使用 `-tags=x11` 构建 —— glibc 2.31，兼容 ALT Linux 10。
- Linux Wayland 版本在 Ubuntu 22.04 上使用原生 Wayland + X11 后端构建 —— glibc 2.35，支持现代合成器。
- CI 验证每个版本要求的最大 glibc（X11 为 `≤ 2.32`，Wayland 为 `≤ 2.36`）—— 回归无法通过。
- Windows 构建不变 —— mingw 输出不依赖 glibc。

> **注意：** 如果 `v1.4.0` 在您的系统上正常工作，不会有什么被破坏 —— `v1.4.1` 只是让相同的应用可移植到更多发行版，并为现代版本添加了原生 Wayland 支持。Windows 产物完全相同。

完整历史：[CHANGELOG.md](/CHANGELOG.md)