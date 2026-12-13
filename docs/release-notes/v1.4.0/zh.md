### 桌面菜单集成
安装 `.deb` 或 `.rpm` 包后，CodePic 现在会出现在桌面应用程序菜单中（KDE、GNOME、Xfce 等）—— 无需再从终端启动。

Standard 和 CJK 版本获得**独立的菜单项**：
- **CodePic** —— Standard 版本（`/usr/bin/codepic`）
- **CodePic (CJK)** —— CJK 版本（`/usr/bin/codepic-cjk`）

两个版本可以并行安装，并从菜单独立启动。

### 多种图标尺寸
应用程序图标现在以 **8 种尺寸**安装 —— 16×16、22×22、24×24、32×32、48×48、64×64、128×128 和 256×256 —— 位于 freedesktop 的 `hicolor` 主题中。因此在菜单、Dock 和窗口切换器中，图标在任何缩放级别下都清晰锐利。

### 使用普通二进制文件代替 `.tar.xz`
Linux 归档 `codepic-linux-amd64.tar.xz` 和 `codepic-linux-amd64-cjk.tar.xz` 已替换为**普通二进制文件** `codepic-linux-amd64` 和 `codepic-linux-amd64-cjk`。无需解压：

```bash
chmod +x codepic-linux-amd64
./codepic-linux-amd64
```