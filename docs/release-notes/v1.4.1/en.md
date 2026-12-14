### Fixed: static Linux binaries

### Fixed: static Linux binaries → two builds for maximum compatibility
The `v1.4.0` Linux binaries were dynamically linked against **glibc 2.34** and failed on distributions with older glibc — most notably **ALT Linux 10** (glibc 2.32) with:

/lib64/libc.so.6: version `GLIBC_2.34' not found (required by codepic)

`v1.4.1` fixes this and goes one step further: Linux is now shipped as **two builds** covering the full range of distributions.

## Which Linux build should I download?

| Build | File suffix | glibc | Backend | For |
| :--- | :--- | :--- | :--- | :--- |
| **X11 (default)** | *none* | 2.31+ | X11, runs through XWayland on Wayland sessions | ALT Linux 10/11, Ubuntu 20.04+, Debian 11+, RHEL 8+ |
| **Wayland-enabled** | `-wayland` | 2.35+ | Native Wayland + X11 fallback | Modern distros: Ubuntu 22.04+, Debian 12+, Fedora 36+, ALT Sisyphus |

**If you're not sure which one to pick — download the X11 build.** It works on every Linux distribution from 2020 onwards, including Wayland sessions (via XWayland, transparent to the user).

Download the Wayland build only if:
- you use a pure Wayland compositor without XWayland (Sway, Hyprland with `xwayland disable`);
- you need native Wayland fractional scaling / per-monitor DPI;
- you're on a modern distro and want the best native experience.

## What's included

**X11 build** (`.deb`, `.rpm`, plain binary, and CLI):
- `codepic-linux-amd64` / `codepic-linux-amd64-cjk` — plain binaries
- `codepic-linux-amd64.deb` / `.rpm` — packages with desktop menu integration and 8 icon sizes
- `codepic-cli-linux-amd64` / `-cjk` — CLI (backend-independent, works everywhere)

**Wayland-enabled build** (plain binary only):
- `codepic-linux-amd64-wayland` / `codepic-linux-amd64-wayland-cjk`

**Windows** (unchanged):
- `codepic-windows-amd64.zip` / `.exe` and CJK variants

## What changed under the hood
- Linux X11 build runs on Ubuntu 20.04 with `-tags=x11` — produces glibc 2.31 binaries compatible with ALT Linux 10.
- Linux Wayland build runs on Ubuntu 22.04 with native Wayland + X11 backends — glibc 2.35, supports modern compositors.
- CI verifies max required glibc per build (`≤ 2.32` for X11, `≤ 2.36` for Wayland) — regressions cannot slip through.
- Windows builds unchanged — mingw output does not depend on glibc.

> **Note:** if `v1.4.0` worked on your system, nothing breaks — `v1.4.1` just makes the same app portable to more distributions and adds native Wayland support for modern ones. Windows artifacts are identical.

Full history: [CHANGELOG.md](/CHANGELOG.md)