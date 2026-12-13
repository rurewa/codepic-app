### Desktop menu integration
After installing the `.deb` or `.rpm` package, CodePic now appears in your desktop application menu (KDE, GNOME, Xfce, and others) — no more launching from a terminal.

The Standard and CJK editions get **separate menu entries**:
- **CodePic** — Standard edition (`/usr/bin/codepic`)
- **CodePic (CJK)** — CJK edition (`/usr/bin/codepic-cjk`)

Both editions can be installed side by side and launched from the menu independently.

### Multiple icon sizes
Application icons are now installed at **8 sizes** — 16×16, 22×22, 24×24, 32×32, 48×48, 64×64, 128×128, and 256×256 — in the freedesktop `hicolor` theme. The icon looks crisp in menus, docks, and window switchers at any zoom level.

### Plain Linux binary instead of `.tar.xz`
The Linux archives `codepic-linux-amd64.tar.xz` and `codepic-linux-amd64-cjk.tar.xz` are replaced with **plain binaries** `codepic-linux-amd64` and `codepic-linux-amd64-cjk`. No extraction needed:

```bash
chmod +x codepic-linux-amd64
./codepic-linux-amd64
```