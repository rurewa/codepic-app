### Editor / Preview tabs
The GUI now uses two full-screen tabs instead of a split view — more room for code and the resulting image, especially on laptops.

Switch with `Ctrl+Tab` or `Alt+1` / `Alt+2`.

### CJK edition
A separate build with the embedded [JetBrains Maple Mono](https://github.com/SpaceTimee/Fusion-JetBrainsMapleMono) font. Comments in Chinese, Japanese, and Korean now render correctly.

Download files with the `-cjk` suffix. Both editions can be installed side by side.

### Three UI languages
English, Русский, 简体中文. Auto-detected from your system, switchable on the fly in **Settings → Interface language**, choice is saved.

### Icons on tabs
Tab icons adapt to the light/dark system theme.

### Known limitations
- **Emoji** are not rendered in either edition (monospace code fonts lack emoji glyphs; `opentype` doesn't support color emoji). Use text markers like `[START]`, `[OK]`, `[WARN]` instead.
- **Ligatures** (`!=` → `≠`, `->` → `→`) are not applied automatically.

Full history: [CHANGELOG.md](https://github.com/rurewa/codepic-app/blob/main/CHANGELOG.md)