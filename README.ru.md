<!-- README-I18N:START -->
[English](./README.md) | **Русский** | [中文](./README.zh.md)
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
  <strong>Локальный скриншотер кода для мессенджеров и документов.</strong><br>
  100% local · никакой телеметрии · никаких сетевых запросов
</p>

> **Что нового в v1.4.1:** две Linux-сборки (X11 + Wayland), фикс glibc для ALT Linux 10. [Подробнее →](https://github.com/rurewa/codepic-app/releases/tag/v1.4.1)

---

**CodePic** превращает фрагмент кода в красивую картинку и кладёт её в буфер обмена — готово для вставки в Telegram, Slack, Discord, документ или презентацию. Вдохновлён [Codeshot](https://www.codeshot.app/), но распространяется бесплатно, работает на Linux и Windows, и весь код остаётся у вас на компьютере.

## 📸 Скриншоты

### Светлая тема
| Редактор | Превью |
|:---:|:---:|
| ![Редактор, светлая тема](screenshots/1.png) | ![Превью, светлая тема](screenshots/2.png) |

### Тёмная тема
| Редактор | Превью |
|:---:|:---:|
| ![Редактор, тёмная тема](screenshots/dark_1.png) | ![Превью, тёмная тема](screenshots/dark_2.png) |

## ✨ Особенности

- 🔒 **100% локально** — код не покидает ваш компьютер, ни одного сетевого запроса.
- 🖥 **Интеграция с меню приложений** — после установки `.deb`/`.rpm` CodePic появляется в меню приложений (KDE, GNOME, Xfce). Standard и CJK получают отдельные пункты.
- 📑 **Вкладки Editor / Preview** — больше места для кода и картинки, особенно на ноутбуках. Переключение: `Ctrl+Tab` или `Alt+1` / `Alt+2`.
- 🌍 **Три языка интерфейса** — English, Русский, 简体中文. Автоопределение по системе, переключение на лету, выбор сохраняется.
- 🎨 **15+ тем подсветки** — Dracula, Monokai, Nord, Solarized, GitHub и другие (на базе Chroma).
- 🧠 **Автоопределение языка** — более 16 популярных языков, включая Go, Python, Rust, TypeScript, SQL и Bash.
- 🎛 **Гибкое оформление** — отступы, скругления, размер шрифта, номера строк, тень, градиент и прозрачный фон.
- 📋 **Копирование в один клик** — готовый PNG сразу в буфере обмена.
- 💾 **Пресеты** — сохранение и загрузка комбинаций «тема + оформление».
- 📦 **Две Linux-сборки** — X11 (glibc 2.31+, работает на ALT Linux 10, Ubuntu 20.04+, Debian 11+) и Wayland-enabled (glibc 2.35+, нативный Wayland на современных дистрибутивах). CLI полностью статический, без зависимости от glibc.
- 🌐 **Кроссплатформенность** — Linux и Windows, GUI и CLI.

## ⚠️ Известные ограничения

- **Эмодзи** не поддерживаются ни в одной редакции. Моноширинные шрифты для кода не содержат эмодзи-глифов, а движок рендеринга (`golang.org/x/image/font/opentype`) не поддерживает цветные эмодзи (`COLR`/`CPAL`). Символ `⚠` (без variation selector) отображается как чёрно-белый глиф; 🚀, ✅ и подобные — не отображаются.
  **Workaround:** используйте текстовые маркеры — `[START]`, `[OK]`, `[WARN]`, `[BUG]` вместо 🚀, ✅, ⚠️, 🐛. Они отображаются корректно и выглядят аккуратно.
- **Лигатуры** (`!=` → `≠`, `->` → `→`) не применяются автоматически: `opentype` не поддерживает OpenType-фичи лигатур. В дорожной карте.
- **Linux backend** — X11-сборка в Wayland-сессиях работает через XWayland (в большинстве случаев прозрачно). Чистые Wayland-композиторы без XWayland (например, Sway с `xwayland disable`) требуют Wayland-сборку.

## 📦 Две редакции

| | Standard | CJK |
| :--- | :--- | :--- |
| Латиница | ✅ | ✅ |
| Кириллица | ✅ | ✅ |
| Греческий | ✅ | ✅ |
| Китайский (简体) | ❌ | ✅ |
| Японский | ❌ | ✅ |
| Корейский | ❌ | ✅ |
| Размер | ~15–20 МБ | ~35–40 МБ |
| Суффикс файлов | `codepic-...` | `codepic-...-cjk` |

**Standard** — для большинства пользователей. **CJK** — если в ваших проектах комментарии на китайском, японском или корейском.

Обе редакции можно установить параллельно — разные имена пакетов и бинарников (`codepic` / `codepic-cjk`). После установки `.deb`/`.rpm` каждая появляется отдельным пунктом в меню приложений.

## 📦 Установка

Скачайте нужный файл со [страницы релизов](https://github.com/rurewa/codepic-app/releases). Файлы CJK-редакции имеют суффикс `-cjk` (например, `codepic-linux-amd64-cjk.deb`).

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
# или
sudo rpm -i ./codepic-linux-amd64.rpm

# CJK
sudo dnf install ./codepic-linux-amd64-cjk.rpm
```

> **Примечание:** пакеты `.deb` и `.rpm` собраны **только для X11** — работают на всех дистрибутивах через XWayland. Wayland-сборка поставляется только как обычный бинарник.

### Любой Linux, без установки

**X11-сборка** (по умолчанию, работает на всех дистрибутивах с 2020 года, glibc 2.31+):

```bash
chmod +x codepic-linux-amd64
./codepic-linux-amd64
```

**Wayland-сборка** (нативный Wayland, только современные дистрибутивы, glibc 2.35+):

```bash
chmod +x codepic-linux-amd64-wayland
./codepic-linux-amd64-wayland
```

> Не уверены, какую выбрать? Используйте **X11-сборку** — она работает везде, включая Wayland-сессии через XWayland.

> **Wayland**: для копирования в буфер обмена требуется `wl-clipboard`.
> Установка: `sudo apt install wl-clipboard` (Debian/Ubuntu), `sudo pacman -S wl-clipboard` (Arch), `sudo dnf install wl-clipboard` (Fedora/ALT).

### Windows

Скачайте `codepic-windows-amd64.zip` (или `codepic-windows-amd64-cjk.zip`), распакуйте, запустите `codepic.exe`.

> ⚠️ Подписи кода нет, поэтому SmartScreen может показать предупреждение при первом запуске — «Подробнее» → «Выполнить в любом случае».

## 🖥 Использование GUI

1. Интерфейс — две вкладки: **Редактор** (сюда вставляется код) и **Превью** (готовая картинка). Переключение: клик по вкладке, `Ctrl+Tab` или `Alt+1`/`Alt+2`.
2. Выберите язык программирования (по умолчанию — «Авто») и тему.
3. Настройте оформление в правой панели: отступы, шрифт, скругления, номера строк, тень, градиент, прозрачность.
4. Нажмите **«Копировать»** — картинка окажется в буфере обмена.
5. Или **«Сохранить…»** — чтобы сохранить PNG в файл.
6. Язык интерфейса выбирается в правой панели → «Настройки» → «Язык интерфейса». По умолчанию определяется по переменным окружения (`LANG`, `LC_ALL`, `LANGUAGE`).

Настройки и последний загруженный пресет сохраняются в:

- **Linux**: `~/.config/codepic/config.json`
- **Windows**: `%AppData%\codepic\config.json`

## ⌨️ Использование CLI (`codepic-cli`)

CLI-версия — это тот же движок без графики. Работает в терминале, в SSH-сессии, в CI, в TTY-контейнере. Идеальна для скриптов, генерации картинок для документации и проверки ядра при разработке.

### Установка

`codepic-cli` лежит в релизе отдельным файлом:

- **Linux Standard**: `codepic-cli-linux-amd64` (статический, без зависимостей).
- **Linux CJK**: `codepic-cli-linux-amd64-cjk`.
- **Windows Standard**: `codepic-cli-windows-amd64.exe`.
- **Windows CJK**: `codepic-cli-windows-amd64-cjk.exe`.

```bash
# Linux: переименовать для удобства
chmod +x codepic-cli-linux-amd64
mv codepic-cli-linux-amd64 codepic-cli

# Windows: переименовать в codepic-cli.exe
```

Для удобства положите `codepic-cli` в `$PATH`.

### Базовые примеры

```bash
# Встроенный пример кода, стиль по умолчанию → out.png
./codepic-cli

# Реальный файл + конкретная тема
./codepic-cli --theme nord cmd/codepic/main.go

# Другое имя выходного файла
./codepic-cli --out result.png --theme dracula internal/render/render.go

# Явно указать язык (если автоопределение ошибается)
./codepic-cli --lang go --theme monokai main.go

# Скопировать сразу в буфер обмена (плюс сохранить PNG)
./codepic-cli --copy --theme gruvbox main.go
```

### Пресеты

```bash
# Сохранить текущий стиль под именем
./codepic-cli --theme monokai --save-preset my-mk
# → preset "my-mk" saved (~/.config/codepic/config.json)

# Посмотреть список сохранённых пресетов
./codepic-cli --list-presets
# → my-mk

# Загрузить пресет и собрать картинку
./codepic-cli --preset my-mk --out mk.png

# Удалить — через редактирование config.json или GUI (в CLI пока нет --remove-preset)
```

### Просмотр доступных тем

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

### Все флаги

| Флаг | По умолчанию | Описание |
| :--- | :--- | :--- |
| `--out FILE` | `out.png` | Путь к выходному PNG |
| `--lang LANG` | `auto` | Язык (`auto`, `go`, `python`, …) |
| `--theme ID` | из конфига | ID темы (`dracula`, `nord`, …) |
| `--preset NAME` | — | Загрузить стиль из пресета |
| `--save-preset NAME` | — | Сохранить текущий стиль как пресет |
| `--list-presets` | — | Показать пресеты и выйти |
| `--list-themes` | — | Показать темы и выйти |
| `--copy` | `false` | Скопировать PNG в буфер обмена |
| `--help` | — | Справка |

### Буфер обмена в CLI

- **Linux + X11**: работает из коробки.
- **Linux + Wayland**: нужен `wl-clipboard` (команда `wl-copy`). Без него CLI не упадёт — напишет `warning: clipboard unavailable`, но PNG сохранит.
- **Windows**: работает из коробки.
- **TTY без графики**: `--copy` выдаст `warning`, PNG всё равно сохранится.

```bash
# Проверить сессию
echo $XDG_SESSION_TYPE   # → x11, wayland или tty

# Установить wl-clipboard для Wayland
sudo apt install wl-clipboard
```

### Проверка, что CLI — статический

```bash
ldd ./codepic-cli
# → not a dynamic executable
```

Это значит, что бинарник не зависит от glibc и запустится на любом Linux-дистрибутиве.

## 🛠 Сборка из исходников

**Требования:** Go 1.26+, для GUI — системные библиотеки Fyne (X11/OpenGL, `libgl1-mesa-dev`, `xorg-dev` на Debian/Ubuntu).

```bash
git clone https://github.com/rurewa/codepic-app.git
cd codepic-app

# CLI (без CGO, быстро) — работает для обеих редакций
CGO_ENABLED=0 go build -o codepic-cli ./cmd/codepic-cli
CGO_ENABLED=0 go build -tags=cjk -o codepic-cli-cjk ./cmd/codepic-cli

# GUI Standard (требует CGO и системных библиотек)
go build -o codepic ./cmd/codepic

# GUI CJK (со встроенным JetBrains Maple Mono)
go build -tags=cjk -o codepic-cjk ./cmd/codepic
```

### Релизная сборка (Linux)

Linux-бинарники собираются в Docker-контейнерах, чтобы контролировать требуемую версию glibc.

**X11-сборка** (по умолчанию, glibc 2.31+, совместима с ALT Linux 10, Ubuntu 20.04+):

```bash
docker run --rm -v "$PWD":/app -w /app -e HOME=/tmp ubuntu:20.04 sh -c '
  apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y \
    gcc libgl1-mesa-dev xorg-dev libxkbcommon-dev ca-certificates curl
  curl -fsSL https://go.dev/dl/go1.24.0.linux-amd64.tar.gz | tar -C /usr/local -xz
  export PATH="/usr/local/go/bin:$PATH"
  CGO_ENABLED=1 go build -tags="x11" -ldflags="-s -w" -o codepic-linux-amd64 ./cmd/codepic
'
```

**Wayland-сборка** (нативный Wayland + X11, glibc 2.35+, для современных дистрибутивов):

```bash
docker run --rm -v "$PWD":/app -w /app -e HOME=/tmp ubuntu:22.04 sh -c '
  apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y \
    gcc libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev wayland-protocols ca-certificates curl
  curl -fsSL https://go.dev/dl/go1.24.0.linux-amd64.tar.gz | tar -C /usr/local -xz
  export PATH="/usr/local/go/bin:$PATH"
  CGO_ENABLED=1 go build -ldflags="-s -w" -o codepic-linux-amd64-wayland ./cmd/codepic
'
```

### Релизная сборка (Windows)

Windows GUI использует `fyne-cross` с mingw — glibc не задействован:

```bash
fyne-cross windows \
  -arch=amd64 \
  -icon assets/icons/icon.png \
  -app-id io.github.rurewa.codepic \
  -name codepic \
  -ldflags=-s -ldflags=-w \
  ./cmd/codepic
```

> **Про `-ldflags`:** флаг передаётся дважды (`-ldflags=-s -ldflags=-w`), потому что `fyne-cross` капризно парсит строку с кавычками `"-s -w"`. Это касается только Windows-сборки — Linux собирается обычным `go build`.

### Иконки

Иконки генерируются скриптом `tools/genicon.py` (требуется Pillow):

```bash
python3 tools/genicon.py
# → assets/icons/icon.png, icon.ico, hicolor/*.png
```

## ✅ Проверено на

- **ALT Linux 10** (glibc 2.32): X11-сборка — обычный бинарник и `.rpm`. Это была исходная проблема `GLIBC_2.34 not found`, исправлена в v1.4.1.
- **ALT Linux 11** (glibc 2.38, KDE Plasma, Wayland): X11-сборка (через XWayland) и Wayland-сборка (нативно). Установка `.rpm`, пункт в меню приложений, обе редакции — Standard и CJK.
- **Linux (любой дистрибутив)**: статический CLI-бинарник, без зависимости от glibc.
- **Windows 10/11**: распаковка `.zip` и запуск (SmartScreen предупредит при первом запуске).

> Нашли проблему в вашем дистрибутиве? [Создайте Issue](https://github.com/rurewa/codepic-app/issues) — отчёты с реальных систем ценнее всего.

## 📄 Лицензия

Проект распространяется под лицензией **MIT**. См. [LICENSE](LICENSE).

## 🙏 Благодарности

- [Fyne](https://fyne.io/) — кроссплатформенный GUI-фреймворк на Go.
- [Chroma](https://github.com/alecthomas/chroma) — подсветка синтаксиса для 200+ языков.
- [fyne-cross](https://github.com/fyne-io/fyne-cross) — кросс-компиляция для Windows.
- [nFPM](https://nfpm.goreleaser.com/) — сборка `.deb` и `.rpm`.
- [JetBrains Maple Mono](https://github.com/SpaceTimee/Fusion-JetBrainsMapleMono) — шрифт CJK-редакции.
- [Codeshot](https://www.codeshot.app/) — вдохновение и референс UX.
- AI-ассистенты **DeepSeek AI** и **Qwen3.8-Max** — помощь в разработке.

## 🗺 Дорожная карта

### Сделано
- [x] v1.0.0 — первый релиз (Linux static musl, Windows)
- [x] CI/CD: GitHub Actions + `fyne-cross`, `.deb`, `.rpm`
- [x] Пресеты оформления
- [x] Сохранение последнего стиля, языка и пресета
- [x] Прозрачный фон
- [x] v1.2.0 — вкладки Editor/Preview, CJK-редакция, i18n (EN/RU/ZH)
- [x] Трилингвальный README (EN/RU/ZH) с переключателем языка
- [x] v1.3.0 — сохранение размера окна, фикс светлых тем
- [x] Многоязычные описания релизов (`docs/release-notes/<tag>/{en,ru,zh}.md`)
- [x] v1.3.1 — фикс отсутствующего Windows GUI-архива
- [x] v1.4.0 — `.desktop` в `.deb`/`.rpm`, интеграция с меню приложений, plain Linux binary
- [x] v1.4.1 — две Linux-сборки (X11 + Wayland), фикс glibc для ALT Linux 10

### Планируется
- [ ] Добавить показ версии в окно приложения
- [ ] Может объединить стандартную и cjk версии в один бинарник?
- [ ] AppImage *(инфраструктура готова)*
- [ ] `--remove-preset` в CLI *(быстро)*
- [ ] Combo `.deb`/`.rpm` с обоими бинарниками (X11 + Wayland) и обёрткой с автоопределением сессии *(если появятся запросы)*
- [ ] Color picker для фона и градиента *(средне)*
- [ ] Лигатуры (`!=` → `≠`, `->` → `→`) *(большая задача: `go-text/typesetting`)*
- [ ] Подсветка кода в редакторе (`TextGrid`) *(большая задача)*
- [ ] Fallback на ч/б эмодзи через Noto Emoji *(если появятся запросы)*

## 📚 Документация

- [CHANGELOG.md](CHANGELOG.md) — полная история изменений
- [README.md](README.md) — English
- [README.zh.md](README.zh.md) — 中文

---

Есть идеи или нашли баг? Создавайте [Issue](https://github.com/rurewa/codepic-app/issues) или присылайте Pull Request.