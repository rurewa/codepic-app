### 编辑器 / 预览标签页
图形界面现在使用两个全屏标签页，取代了分栏视图 —— 为代码和生成的图片提供更多空间，尤其适合笔记本电脑。

切换方式：`Ctrl+Tab` 或 `Alt+1` / `Alt+2`。

### CJK 版本
一个独立的构建版本，内置 [JetBrains Maple Mono](https://github.com/SpaceTimee/Fusion-JetBrainsMapleMono) 字体。中文、日文和韩文注释现在可以正确显示。

下载带 `-cjk` 后缀的文件。两个版本可以并行安装。

### 三种界面语言
English、Русский、简体中文。根据系统自动检测，可在 **设置 → 界面语言** 中实时切换，选择会被保存。

### 标签页图标
标签页图标会跟随系统的浅色/深色主题。

### 已知限制
- **Emoji** 在两个版本中均不显示（等宽代码字体不包含 Emoji 字形，`opentype` 不支持彩色 Emoji）。请使用文本标记：`[START]`、`[OK]`、`[WARN]`。
- **连字（Ligatures）**（`!=` → `≠`、`->` → `→`）不会被自动应用。

完整历史：[CHANGELOG.md](https://github.com/rurewa/codepic-app/blob/main/CHANGELOG.md)