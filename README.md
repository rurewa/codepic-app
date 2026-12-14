<!-- README-I18N:START -->
**English** | [Русский](./README.ru.md) | [中文](./README.zh.md)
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
  <strong>Local code screenshotter for messengers and documents.</strong><br>
  100% local · no telemetry · no network calls
</p>

> **What's new in v1.4.1:** dual Linux builds (X11 + Wayland), fixed ALT Linux 10 glibc issue. [Read more →](https://github.com/rurewa/codepic-app/releases/tag/v1.4.1)

---

**CodePic** turns a code snippet into a beautiful image and puts it on your clipboard — ready to paste into Telegram, Slack, Discord, a document, or a presentation. Inspired by [Codeshot](https://www.codeshot.app/), but free, open-source, available on Linux and Windows, and your code never leaves your computer.

## 📸 Screenshots

### Light theme
| Editor | Preview |
|:---:|:---:|
| ![Editor, light theme](screenshots/1.png) | ![Preview, light theme](screenshots/2.png) |

### Dark theme
| Editor | Preview |
|:---:|:---:|
| ![Editor, dark theme](screenshots/dark_1.png) | ![Preview, dark theme](screenshots/dark_2.png) |

## ✨ Features

- 🔒 **100% local** — your code never leaves your computer; zero network requests.
- 🖥 **Desktop menu integration** — after installing `.deb`/`.rpm`, CodePic appears in your application menu (KDE, GNOME, Xfce). Standard and CJK editions get separate entries.
- 📑 **Editor / Preview tabs** — more room for code and the image, especially on laptops. Switch with `Ctrl+Tab` or `Alt+1` / `Alt+2`.
- 🌍 **Three UI languages** — English, Русский, 简体中文. Auto-detected from the system, switchable on the fly, choice is saved.
- 🎨 **15+ syntax themes** — Dracula, Monokai, Nord, Solarized, GitHub, and more (powered by Chroma).
- 🧠 **Automatic language detection** — 16+ popular languages, including Go, Python, Rust, TypeScript, SQL, and Bash.
- 🎛 **Flexible styling** — padding, corner radius, font size, line numbers, shadow, gradient, and transparent background.
- 📋 **One-click copy** — ready PNG straight to your clipboard.
- 💾 **Presets** — save and load combinations of "theme + styling".
- 📦 **Dual Linux builds** — X11 (glibc 2.31+, works on ALT Linux 10, Ubuntu 20.04+, Debian 11+) and Wayland-enabled (glibc 2.35+, native Wayland on modern distros). CLI is fully static with no glibc dependency.
- 🌐 **Cross-platform** — Linux and Windows, both GUI and CLI.

## ⚠️ Known limitations

- **Emoji** are not supported in either edition. Monospace code fonts don't contain emoji glyphs, and the rendering engine (`golang.org/x/image/font/opentype`) doesn't support color emoji (`COLR`/`CPAL`). The symbol `⚠` (without variation selector) is rendered as a black-and-white glyph; 🚀, ✅ and similar are not rendered at all.
  **Workaround:** use text markers — `[START]`, `[OK]`, `[WARN]`, `[BUG]` instead of 🚀, ✅, ⚠️, 🐛. They render correctly and look neat.
- **Ligatures** (`!=` → `≠`, `->` → `→`) are not applied automatically: `opentype` doesn't support OpenType ligature features. On the roadmap.
- **Linux backend** — X11 build runs through XWayland on Wayland sessions (transparent in most cases). Pure Wayland compositors without XWayland (e.g., Sway with `xwayland disable`) require the Wayland-enabled build.

## 📦 Two editions

| | Standard | CJK |
| :--- | :--- | :--- |
| Latin | ✅ | ✅ |
| Cyrillic | ✅ | ✅ |
| Greek | ✅ | ✅ |
| Chinese (简体) | ❌ | ✅ |
| Japanese | ❌ | ✅ |
| Korean | ❌ | ✅ |
| Size | ~15–20 MB | ~35–40 MB |
| File suffix | `codepic-...` | `codepic-...-cjk` |

**Standard** — for most users. **CJK** — if your projects have comments in Chinese, Japanese, or Korean.

Both editions can be installed side by side — different package and binary names (`codepic` / `codepic-cjk`). After installing the `.deb`/`.rpm` package, each appears as a separate entry in your desktop application menu.

## 📦 Installation

Download the file you need from the [Releases page](https://github.com/rurewa/codepic-app/releases). CJK edition files have a `-cjk` suffix (e.g., `codepic-linux-amd64-cjk.deb`).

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
# or
sudo rpm -i ./codepic-linux-amd64.rpm

# CJK
sudo dnf install ./codepic-linux-amd64-cjk.rpm
```

> **Note:** `.deb` and `.rpm` packages are **X11-only** — they work on all distros via XWayland. The Wayland-enabled build is shipped as a plain binary only.

### Any Linux, no installation

**X11 build** (default, works on all distros from 2020+, glibc 2.31+):

```bash
chmod +x codepic-linux-amd64
./codepic-linux-amd64
```

**Wayland build** (native Wayland, modern distros only, glibc 2.35+):

```bash
chmod +x codepic-linux-amd64-wayland
./codepic-linux-amd64-wayland
```

> Not sure which to pick? Use the **X11 build** — it works everywhere, including Wayland sessions through XWayland.

> **Wayland**: copying to the clipboard requires `wl-clipboard`.
> Install: `sudo apt install wl-clipboard` (Debian/Ubuntu), `sudo pacman -S wl-clipboard` (Arch), `sudo dnf install wl-clipboard` (Fedora/ALT).

### Windows

Download `codepic-windows-amd64.zip` (or `codepic-windows-amd64-cjk.zip`), unpack, and run `codepic.exe`.

> ⚠️ The code is not signed, so SmartScreen may show a warning on first launch — click "More info" → "Run anyway".

## 🖥 Using the GUI

1. The interface has two tabs: **Editor** (paste your code here) and **Preview** (the resulting image). Switch with a tab click, `Ctrl+Tab`, or `Alt+1`/`Alt+2`.
2. Choose the programming language (default: "Auto") and theme.
3. Adjust styling in the right panel: padding, font, corner radius, line numbers, shadow, gradient, transparency.
4. Click **"Copy"** — the image is now on your clipboard.
5. Or click **"Save…"** — to save the PNG to a file.
6. The UI language is selected in the right panel → "Settings" → "Interface language". By default it's auto-detected from environment variables (`LANG`, `LC_ALL`, `LANGUAGE`).

Settings and the last loaded preset are saved to:

- **Linux**: `~/.config/codepic/config.json`
- **Windows**: `%AppData%\codepic\config.json`

## ⌨️ Using the CLI (`codepic-cli`)

The CLI is the same engine without the GUI. It works in a terminal, in SSH sessions, in CI, and in TTY containers. Ideal for scripts, generating documentation images, and testing the core during development.

### Installation

`codepic-cli` ships as a separate file in the release:

- **Linux Standard**: `codepic-cli-linux-amd64` (static, no dependencies).
- **Linux CJK**: `codepic-cli-linux-amd64-cjk`.
- **Windows Standard**: `codepic-cli-windows-amd64.exe`.
- **Windows CJK**: `codepic-cli-windows-amd64-cjk.exe`.

```bash
# Linux: rename for convenience
chmod +x codepic-cli-linux-amd64
mv codepic-cli-linux-amd64 codepic-cli

# Windows: rename to codepic-cli.exe
```

For convenience, put `codepic-cli` in your `$PATH`.

### Basic examples

```bash
# Built-in sample code, default style → out.png
./codepic-cli

# Real file + specific theme
./codepic-cli --theme nord cmd/codepic/main.go

# Custom output filename
./codepic-cli --out result.png --theme dracula internal/render/render.go

# Explicitly specify language (if auto-detection fails)
./codepic-cli --lang go --theme monokai main.go

# Copy straight to clipboard (also saves the PNG)
./codepic-cli --copy --theme gruvbox main.go
```

### Presets

```bash
# Save the current style under a name
./codepic-cli --theme monokai --save-preset my-mk
# → preset "my-mk" saved (~/.config/codepic/config.json)

# List saved presets
./codepic-cli --list-presets
# → my-mk

# Load a preset and build the image
./codepic-cli --preset my-mk --out mk.png

# Delete — via config.json editing or the GUI (no --remove-preset in CLI yet)
```

### List available themes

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

### All flags

| Flag | Default | Description |
| :--- | :--- | :--- |
| `--out FILE` | `out.png` | Output PNG path |
| `--lang LANG` | `auto` | Language (`auto`, `go`, `python`, …) |
| `--theme ID` | from config | Theme ID (`dracula`, `nord`, …) |
| `--preset NAME` | — | Load style from a preset |
| `--save-preset NAME` | — | Save current style as a preset |
| `--list-presets` | — | List presets and exit |
| `--list-themes` | — | List themes and exit |
| `--copy` | `false` | Copy PNG to clipboard |
| `--help` | — | Show help |

### Clipboard in the CLI

- **Linux + X11**: works out of the box.
- **Linux + Wayland**: requires `wl-clipboard` (the `wl-copy` command). Without it, the CLI won't crash — it will print `warning: clipboard unavailable` but still save the PNG.
- **Windows**: works out of the box.
- **TTY without GUI**: `--copy` will print a warning, but the PNG is still saved.

```bash
# Check the session
echo $XDG_SESSION_TYPE   # → x11, wayland, or tty

# Install wl-clipboard for Wayland
sudo apt install wl-clipboard
```

### Verify the CLI is static

```bash
ldd ./codepic-cli
# → not a dynamic executable
```

This means the binary doesn't depend on glibc and will run on any Linux distribution.

## 🛠 Building from source

**Requirements:** Go 1.26+, and for the GUI — Fyne system libraries (X11/OpenGL, `libgl1-mesa-dev`, `xorg-dev` on Debian/Ubuntu).

```bash
git clone https://github.com/rurewa/codepic-app.git
cd codepic-app

# CLI (no CGO, fast) — works for both editions
CGO_ENABLED=0 go build -o codepic-cli ./cmd/codepic-cli
CGO_ENABLED=0 go build -tags=cjk -o codepic-cli-cjk ./cmd/codepic-cli

# GUI Standard (requires CGO and system libraries)
go build -o codepic ./cmd/codepic

# GUI CJK (with embedded JetBrains Maple Mono)
go build -tags=cjk -o codepic-cjk ./cmd/codepic
```

### Release build (Linux)

Linux binaries are built inside Docker containers to control the required glibc version.

**X11 build** (default, glibc 2.31+, compatible with ALT Linux 10, Ubuntu 20.04+):

```bash
docker run --rm -v "$PWD":/app -w /app -e HOME=/tmp ubuntu:20.04 sh -c '
  apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y \
    gcc libgl1-mesa-dev xorg-dev libxkbcommon-dev ca-certificates curl
  curl -fsSL https://go.dev/dl/go1.24.0.linux-amd64.tar.gz | tar -C /usr/local -xz
  export PATH="/usr/local/go/bin:$PATH"
  CGO_ENABLED=1 go build -tags="x11" -ldflags="-s -w" -o codepic-linux-amd64 ./cmd/codepic
'
```

**Wayland build** (native Wayland + X11, glibc 2.35+, for modern distros):

```bash
docker run --rm -v "$PWD":/app -w /app -e HOME=/tmp ubuntu:22.04 sh -c '
  apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y \
    gcc libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev wayland-protocols ca-certificates curl
  curl -fsSL https://go.dev/dl/go1.24.0.linux-amd64.tar.gz | tar -C /usr/local -xz
  export PATH="/usr/local/go/bin:$PATH"
  CGO_ENABLED=1 go build -ldflags="-s -w" -o codepic-linux-amd64-wayland ./cmd/codepic
'
```

### Release build (Windows)

Windows GUI uses `fyne-cross` with mingw — no glibc involved:

```bash
fyne-cross windows \
  -arch=amd64 \
  -icon assets/icons/icon.png \
  -app-id io.github.rurewa.codepic \
  -name codepic \
  -ldflags=-s -ldflags=-w \
  ./cmd/codepic
```

> **About `-ldflags` for `fyne-cross`:** the flag is passed twice (`-ldflags=-s -ldflags=-w`) because `fyne-cross` parses the quoted string `"-s -w"` unpredictably. This applies only to the Windows build — Linux uses plain `go build`.

### Icons

Icons are generated by the `tools/genicon.py` script (requires Pillow):

```bash
python3 tools/genicon.py
# → assets/icons/icon.png, icon.ico, hicolor/*.png
```

## ✅ Tested on

- **ALT Linux 10** (glibc 2.32): X11 build — plain binary and `.rpm`. This was the original `GLIBC_2.34 not found` issue, fixed in v1.4.1.
- **ALT Linux 11** (glibc 2.38, KDE Plasma, Wayland): X11 build (via XWayland) and Wayland build (native). `.rpm` install, desktop menu entry, both Standard and CJK editions.
- **Linux (any distro)**: static CLI binary, no glibc dependency.
- **Windows 10/11**: `.zip` extract and run (SmartScreen warning expected on first launch).

> Found an issue on your distribution? [Open an issue](https://github.com/rurewa/codepic-app/issues) — reports from real systems are the most valuable.

## 📄 License

This project is distributed under the **MIT** license. See [LICENSE](LICENSE).

## 🙏 Acknowledgements

- [Fyne](https://fyne.io/) — cross-platform GUI framework for Go.
- [Chroma](https://github.com/alecthomas/chroma) — syntax highlighting for 200+ languages.
- [fyne-cross](https://github.com/fyne-io/fyne-cross) — Windows cross-compilation.
- [nFPM](https://nfpm.goreleaser.com/) — building `.deb` and `.rpm` packages.
- [JetBrains Maple Mono](https://github.com/SpaceTimee/Fusion-JetBrainsMapleMono) — font for the CJK edition.
- [Codeshot](https://www.codeshot.app/) — inspiration and UX reference.
- AI assistants **DeepSeek AI** and **Qwen3.8-Max** — development assistance.

## 🗺 Roadmap

### Done
- [x] v1.0.0 — first release (Linux static musl, Windows)
- [x] CI/CD: GitHub Actions + `fyne-cross`, `.deb`, `.rpm`
- [x] Styling presets
- [x] Saving the last style, language, and preset
- [x] Transparent background
- [x] v1.2.0 — Editor/Preview tabs, CJK edition, i18n (EN/RU/ZH)
- [x] Multilingual README (EN/RU/ZH) with language switcher
- [x] v1.3.0 — saving window size, light theme fix
- [x] Multilingual release notes (`docs/release-notes/<tag>/{en,ru,zh}.md`)
- [x] v1.3.1 — fix missing Windows GUI archive in the release pipeline
- [x] v1.4.0 — `.desktop` files in `.deb`/`.rpm`, desktop menu integration, plain Linux binary
- [x] v1.4.1 — dual Linux builds (X11 + Wayland), fix ALT Linux 10 glibc issue

### Planned
- [ ] AppImage *(infrastructure ready)*
- [ ] `--remove-preset` in CLI *(quick)*
- [ ] Combo `.deb`/`.rpm` with both X11 and Wayland binaries + session auto-detect wrapper *(if requested)*
- [ ] Color picker for background and gradient *(medium)*
- [ ] Ligatures (`!=` → `≠`, `->` → `→`) *(large task: `go-text/typesetting`)*
- [ ] Syntax highlighting in the editor (`TextGrid`) *(large task)*
- [ ] Black-and-white emoji fallback via Noto Emoji *(if requested)*

## 📚 Documentation

- [CHANGELOG.md](CHANGELOG.md) — full history of changes
- [README.ru.md](README.ru.md) — Русский
- [README.zh.md](README.zh.md) — 中文

---

Have an idea or found a bug? Open an [Issue](https://github.com/rurewa/codepic-app/issues) or send a Pull Request.