### 窗口大小
CodePic 现在会记住窗口大小，重启后恢复。调整一次窗口大小，下次启动时将以相同尺寸打开。

如果窗口打开后过小（例如切换显示器后），使用 `--reset-window` 参数将其重置为 1400×900：

```bash
codepic --reset-window
```

> 注意： 窗口位置不会被保存。Fyne 的公开 API 不提供位置读取（desktop.Window 没有 Position() 方法），而在 Wayland 上位置由合成器控制。

### 修复：浅色主题下文本消失

在 v1.2.0 及更早版本中，许多浅色主题（GitHub Light、Solarized Light、Gruvbox Light、Friendly、Visual Studio、Xcode、Tango、Emacs）会导致部分代码不可见 —— 没有明确语法颜色的标记会回退到透明前景色。

现已修复：当 Background.Colour 未设置时，会从 Text 条目读取前景色，并根据背景亮度做兜底（浅色背景用黑色，深色背景用米白色）。

完整历史：`CHANGELOG.md`