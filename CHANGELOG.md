# Changelog

> For a quick overview of the latest release in your language, see the [README](./README.md).

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Planned
- AppImage in the CI release pipeline
- `--remove-preset` flag in CLI
- Color picker for background and gradient
- Ligatures support (`!=` → `≠`, `->` → `→`)
- Syntax highlighting in the editor (`TextGrid` preview)
- Black-and-white emoji fallback via Noto Emoji

## [1.4.1] - 2026-12-14

### Fixed
- Linux binaries and packages were dynamically linked against glibc 2.34,
  failing on distributions with older glibc — most notably **ALT Linux 10**
  (glibc 2.32) with:

  /lib64/libc.so.6: version `GLIBC_2.34' not found (required by codepic)


### Changed
- **Linux distribution split into two builds:**
- **X11 build** (default, no suffix) — compiled on Ubuntu 20.04 with
  `-tags=x11`, requires glibc ≥ 2.31. Works on ALT Linux 10/11,
  Ubuntu 20.04+, Debian 11+, RHEL 8+. On Wayland sessions it runs
  through XWayland (transparent to the user). Includes `.deb`, `.rpm`,
  plain binary, and CLI.
- **Wayland-enabled build** (`-wayland` suffix) — compiled on Ubuntu 22.04
  with native Wayland + X11 backends, requires glibc ≥ 2.35. For modern
  distros (Ubuntu 22.04+, Debian 12+, Fedora 36+, ALT Sisyphus) and
  pure Wayland compositors without XWayland (Sway, Hyprland with
  `xwayland disable`). Plain binary only.
- CI verifies the maximum required glibc version for each build
(`≤ 2.32` for X11, `≤ 2.36` for Wayland) and fails if the limit is
exceeded — preventing regressions.
- Windows builds unchanged — mingw output does not depend on glibc.

## [1.4.0] - 2026-12-13


## [1.4.0] - 2026-12-13

### Added
- `.desktop` files in `.deb`/`.rpm` packages — CodePic now appears in the
  desktop application menu (KDE, GNOME, Xfce, etc.) after installation.
- Separate menu entries for Standard and CJK editions — **CodePic** and
  **CodePic (CJK)** — both can be installed side by side.
- Application icons installed at 8 sizes (16, 22, 24, 32, 48, 64, 128, 256)
  in the freedesktop `hicolor` theme, for crisp rendering in menus, docks,
  and window switchers.
- CI validates `.desktop` files with `desktop-file-validate` and verifies
  all 8 icon sizes exist before packaging.

### Changed
- **Linux distribution format:** `codepic-linux-amd64.tar.xz` and
  `codepic-linux-amd64-cjk.tar.xz` replaced with plain binaries
  `codepic-linux-amd64` and `codepic-linux-amd64-cjk`. No extraction
  needed — `chmod +x && ./codepic-linux-amd64`.
  This is a **breaking change for automated downloads** — update scripts
  that reference `.tar.xz`. The `.deb` and `.rpm` packages are unchanged.

## [1.3.1] - 2026-12-09

### Fixed
- Windows GUI archive (`codepic-windows-amd64.zip` / `-cjk.zip`) was missing
  from the v1.3.0 release because the `Collect artifacts` step in CI did not
  fail when `find` returned an empty result. The step now:
  - fails loudly if neither `.zip` nor `.exe` is found;
  - supports both `fyne-cross` output formats (`.zip` and bare `.exe`,
    repackaging the latter into `.zip` on the fly);
  - sanity-checks that the Standard job gets a non-CJK archive and the CJK
    job gets a CJK one.
- CJK pattern in `Collect artifacts` (`*-cjk-*`) did not match `fyne-cross`
  output `codepic-cjk.zip` (dot after `cjk`, not hyphen). The pattern is now
  `*-cjk*`, which matches both `codepic-cjk.zip` and
  `codepic-windows-amd64-cjk.zip`.
- Added a `Verify expected artifacts are present` step in the release job
  that aborts publication if any of the 12 expected files is missing.

## [1.3.0] - 2026-12-07

### Added
- Saving window size across restarts.
- `--reset-window` flag to reset the window size to defaults (1400×900).

### Fixed
- Text disappearing in light themes (GitHub Light, Solarized Light,
  Gruvbox Light, Friendly, Visual Studio, Xcode, Tango, Emacs). The foreground
  color is now read from the `Text` entry when `Background.Colour` is unset,
  with a luminance-based fallback (black on light background, off-white on
  dark) as a safety net.
  This bug existed since v1.0.0 but only affected light themes.

### Known limitations
- Window position is not saved — Fyne's public API does not expose it
  (`desktop.Window` has no `Position()`), and on Wayland the compositor
  controls window position.

## [1.2.0] - 2026-12-05

### Added
- **Editor/Preview tabs** in the GUI — switch with `Ctrl+Tab` or `Alt+1`/`Alt+2`. Replaces the split-view layout for more room on laptops.
- **CJK edition** with embedded [JetBrains Maple Mono](https://github.com/SpaceTimee/Fusion-JetBrainsMapleMono) font. Supports Chinese (Simplified), Japanese, and Korean comments. Distributed as files with the `-cjk` suffix.
- **Internationalization** (i18n): English, Russian, and Chinese (Simplified) UI languages.
- **Automatic system language detection** via `LANG`, `LC_ALL`, `LANGUAGE`.
- **UI language selector** in the Settings section of the sidebar.
- **Multilingual README** (English, Russian, Chinese) with a language switcher.
- **Tab icons** that adapt to the system light/dark theme.
- **Transparent background** option in styling — PNG is saved with an alpha channel.

### Changed
- GUI layout: split-view replaced with Editor/Preview tabs.
- Release pipeline builds both Standard and CJK editions (12 artifacts total).
- `release.yml` now skips the release job on `workflow_dispatch` — a tag is required for publishing.

### Fixed
- `fyne-cross` build failure caused by an empty `-tags` flag on the Standard edition.

### Known limitations
- Emoji are not rendered (monospace code fonts lack emoji glyphs; `opentype` doesn't support color emoji).
- Ligatures (`!=` → `≠`, `->` → `→`) are not applied automatically.

## [1.1.0] - not released

Tag `v1.1.0` was created during CI troubleshooting but was never published as a release. All changes from this period were rolled into `1.2.0`.

## [1.0.0] - 2026-11-28

### Added
- Initial public release.
- **GUI application** (Fyne) for Linux and Windows.
- **CLI application** (`codepic-cli`) for headless and scripted use.
- **Syntax highlighting** for 16+ languages via [Chroma](https://github.com/alecthomas/chroma).
- **15+ color themes** — Dracula, Monokai, Nord, Solarized, GitHub, Gruvbox, and more.
- **Automatic language detection** from code content.
- **Styling options**: padding, corner radius, font size, line numbers, window dots, shadow, gradient.
- **Copy to clipboard** as PNG (X11, Wayland with `wl-clipboard`, Windows).
- **Save to PNG** dialog with the default directory set to `$HOME`.
- **Presets**: save, load, and delete named styling combinations.
- **Persistent settings**: last style, language, and preset are restored on next launch.
- **Static Linux binary** (musl, no glibc dependency).
- **Cross-platform builds**: Linux (`.tar.xz`, `.deb`, `.rpm`) and Windows (`.zip`, `.exe`).
- **Application icons** generated by `tools/genicon.py`.
- **CI/CD**: GitHub Actions + `fyne-cross`, `.deb`/`.rpm` packaging via [nFPM](https://nfpm.goreleaser.com/).

### Known limitations
- Emoji are not rendered.
- Ligatures are not applied automatically.
- Wayland requires `wl-clipboard` for clipboard operations.
- Windows binaries are not signed (SmartScreen warning on first launch).

[Unreleased]: https://github.com/rurewa/codepic-app/compare/v1.4.1...HEAD
[1.4.1]: https://github.com/rurewa/codepic-app/compare/v1.4.0...v1.4.1
[1.4.0]: https://github.com/rurewa/codepic-app/compare/v1.3.1...v1.4.0
[1.3.1]: https://github.com/rurewa/codepic-app/compare/v1.3.0...v1.3.1
[1.3.0]: https://github.com/rurewa/codepic-app/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/rurewa/codepic-app/compare/v1.0.0...v1.2.0
[1.0.0]: https://github.com/rurewa/codepic-app/releases/tag/v1.0.0