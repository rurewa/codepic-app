### Window size
CodePic now remembers the window size across restarts — resize the window once, and it opens at the same dimensions next time.

If the window opens too small (e.g., after switching monitors), use the `--reset-window` flag to reset it to 1400×900:

```bash
codepic --reset-window
```

> Note: window position is not saved. Fyne's public API does not expose it (desktop.Window has no Position() method), and on Wayland the compositor controls window position.

### Fixed: text disappearing in light themes

In v1.2.0 and earlier, many light themes (GitHub Light, Solarized Light, Gruvbox Light, Friendly, Visual Studio, Xcode, Tango, Emacs) rendered part of the code invisible — tokens without an explicit syntax color fell back to a transparent foreground.

This is now fixed: the foreground color is read from the Text entry when Background.Colour is unset, with a luminance-based fallback (black on light background, off-white on dark).

Full history: `CHANGELOG.md`