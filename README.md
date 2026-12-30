<div align="center">

<img src="assets/icon-256.png" alt="Kapok Icon" width="96" height="96" />

# Kapok (木棉)

**A clean, airy, cross-platform plain-text & code editor built with Go and native GPU UI.**

[![Latest Release](https://img.shields.io/github/v/release/cuikaipeng/kapok?color=D8533E&label=Release)](https://github.com/cuikaipeng/kapok/releases/latest)
[![Go Version](https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Zero CGO](https://img.shields.io/badge/CGO__ENABLED-0-2E7B55)](https://go.dev/)
[![Platforms](https://img.shields.io/badge/macOS%20%7C%20Windows%20%7C%20Linux-native%20GPU-4A5CD1)](#download--install)
[![License: MIT](https://img.shields.io/badge/License-MIT-3B6FA8.svg)](LICENSE)

**English** · [简体中文](README.zh-CN.md)

</div>

---

Inspired by the calm, focused craftsmanship of [CotEditor](https://github.com/coteditor/CotEditor), **Kapok** brings a lightweight, zero-CGO native desktop text editor to **macOS, Windows, and Linux**. Built on [MyGo](https://github.com/egoist/mygo)'s native GPU UI engine (Metal / Direct3D 11 / OpenGL·Vulkan), Kapok launches instantaneously, feels crisp and responsive, and stays quietly out of your way while you write or read code.

<p align="center">
  <img src="docs/images/kapok-paper.png" alt="Kapok Main Window — Kapok Paper Light Theme" width="100%" />
</p>

## Highlights

- **Native GPU UI & Single Binary (`CGO_ENABLED=0`)**: No Electron, no browser runtime, no WebView. Compiles to a single standalone executable for macOS, Windows, and Linux with low memory overhead and smooth 60/120Hz rendering.
- **7 Unified Light + Dark Theme Families**: Defaults to **Follow System** appearance (`System` / `Light` / `Dark`). Each theme pairs cohesive Light and Dark variants under one identity—switching your OS to Dark Mode preserves your chosen theme's aesthetic automatically.
- **Tactile Desktop Feel**:
  - macOS `NSScrollView`-calibrated exponential overscroll elasticity with crisp edge resistance and zero-lag snap-back.
  - Smooth spring-animated Left Sidebar & Right Inspector with drag-to-resize dividers and double-click width reset.
  - Unsaved-tab close confirmation dialog and optional debounced **Auto-Save** (enabled by default for existing disk files).
- **Standalone Two-Column Settings & macOS-Style Toolbar Customization**:
  - Dedicated preferences window (`Cmd/Ctrl + ,`) with segmented controls and minimal grouped cards.
  - Exclusive drag-and-drop **Titlebar Toolbar** customization: drag buttons up from the tray into exact titlebar insertion slots, reorder horizontally with a live insertion indicator, or drag down/off to hide (Settings stays permanently pinned).
- **5 Built-in Open-Source Coding Fonts**: Embeds **JetBrains Mono**, **Fira Code**, **IBM Plex Mono**, **Source Code Pro**, and **Hack** with live specimen cards, alongside automatic discovery of locally installed system monospace fonts.
- **Serious Plain-Text & Code Engineering**:
  - **37+ syntax highlighters** with automatic filename & shebang detection, multi-cursor editing, soft wrap, invisible characters, indent guides, rainbow brackets, **Split Editor**, and Git `HEAD` gutter markers + **Diff View**.
  - **13 text encodings** (`UTF-8`, `UTF-8 BOM`, `UTF-16 LE/BE`, `GB18030`, `GBK`, `Big5`, `Shift JIS`, `EUC-JP`, `ISO-2022-JP`, `EUC-KR`, `Windows-1252`, `ISO-8859-1`) with auto-detection, Reopen-with-Encoding, and an **Incompatible Characters** checker.
  - Real-time **Unicode Character Inspector** at the caret (`U+XXXX`, official Unicode name, category, UTF-8 / UTF-16 hex).
  - Full PCRE/ICU-style **Regex Find & Replace** via `regexp2` (lookahead, lookbehind, and `$1`/`$2` backreferences).
  - Live **Auto-Space CJK & Latin** (`中英文自动加空格`) while typing (respecting IME composition, URLs, and inline code) plus one-click text transforms (sort, deduplicate, reverse, trim trailing spaces, format/minify JSON, Unicode NFC/NFD).
- **Bilingual UI & Built-in Updates**: Defaults to your OS language (**English** and **简体中文**) with instant live switching, plus automatic and manual update checks via `mygo.Updater` and GitHub Releases.

---

## Visual Tour

### Pure White (CotEditor-Inspired) & Live Font Picker

<p align="center">
  <img src="docs/images/pure-white.png" alt="Kapok Pure White Theme with JetBrains Mono" width="100%" />
</p>

### Standalone Settings — Unified Light/Dark Themes, Toolbar Drag-and-Drop & Fonts

<table>
  <tr>
    <td width="50%">
      <img src="docs/images/settings-light.png" alt="Settings — Light Appearance" />
      <p align="center"><sub>Unified Theme Families (Light)</sub></p>
    </td>
    <td width="50%">
      <img src="docs/images/settings-dark.png" alt="Settings — Automatic Dark Appearance" />
      <p align="center"><sub>Same Theme Family Automatically in Dark</sub></p>
    </td>
  </tr>
  <tr>
    <td width="50%">
      <img src="docs/images/settings-toolbar.png" alt="Settings — Customize Toolbar Drag and Drop" />
      <p align="center"><sub>macOS-Style Exclusive Toolbar Drag-and-Drop</sub></p>
    </td>
    <td width="50%">
      <img src="docs/images/settings-fonts.png" alt="Settings — Open-Source Coding Font Picker" />
      <p align="center"><sub>5 Bundled Open-Source Fonts + System Monospace</sub></p>
    </td>
  </tr>
</table>

---

## Built-in Theme Families

| Theme ID | Name | Light Palette | Dark Palette |
| :--- | :--- | :--- | :--- |
| `kapok-paper` | **Kapok Paper (木棉宣纸)** | Warm paper `#FAF8F4` · Vermilion `#D8533E` | Charcoal ink `#191715` · Warm coral `#EE7459` |
| `pure-white` | **Pure White (纯净素白)** | Classic white `#FFFFFF` · System blue `#006CE0` | Neutral slate `#1E1E1E` · Sky blue `#4DA3FF` |
| `porcelain-mist` | **Porcelain Mist (青瓷薄雾)** | Cool mist `#F6FAFA` · Pine teal `#1D6F69` | Deep sea `#131C1E` · Aqua `#59C2BA` |
| `morning-linen` | **Morning Linen (晨光亚麻)** | Book cream `#FCF7EE` · Terracotta `#BE6329` | Warm walnut `#1D1813` · Amber `#E38D4F` |
| `nordic-fjord` | **Nordic Fjord (北欧冰峡)** | Crisp frost `#F6F8FB` · Fjord blue `#3B6FA8` | Polar slate `#1E2430` · Ice cyan `#7CC4DF` |
| `forest-moss` | **Forest Moss (松林苔影)** | Soft birch `#F6F9F6` · Forest green `#2E7B55` | Deep moss `#1A201D` · Sage `#70BA92` |
| `graphite-ink` | **Graphite Ink (墨砚灰调)** | Swiss white `#FAFAFC` · Indigo `#4A5CD1` | Inkstone `#161920` · Periwinkle `#7C8FF2` |

---

## Key Shortcuts

| Shortcut | Action |
| :--- | :--- |
| `Cmd/Ctrl + N` | New Document |
| `Cmd/Ctrl + O` / `Cmd/Ctrl + Shift + O` | Open File / Open Folder |
| `Cmd/Ctrl + S` / `Cmd/Ctrl + Shift + S` | Save / Save As |
| `Cmd/Ctrl + W` | Close Tab (prompts when modified) |
| `Cmd/Ctrl + F` | Inline Quick Find |
| `Cmd/Ctrl + Shift + F` | Advanced Regex Find & Replace (`regexp2`) |
| `Cmd/Ctrl + G` | Go to Line |
| `Cmd/Ctrl + Shift + P` | Command Palette |
| `Cmd/Ctrl + \` | Toggle Left Sidebar (Files / Outline) |
| `Cmd/Ctrl + I` | Toggle Right Inspector (Stats / Unicode / Encoding) |
| `Cmd/Ctrl + ,` | Open Settings Window |
| `Cmd/Ctrl + =` / `-` / `0` | Zoom In / Zoom Out / Reset Zoom |
| `Cmd/Ctrl + Shift + [` / `]` | Previous / Next Tab |

---

## Download & Install

Grab prebuilt binaries from **[GitHub Releases](https://github.com/cuikaipeng/kapok/releases/latest)**:

- **macOS (Apple Silicon & Intel)**: Download `Kapok-*-macOS-Apple-Silicon.dmg` (M1–M4) or `Kapok-*-macOS-Intel.dmg` and drag **Kapok.app** to Applications, or install automatically via script:
  ```sh
  curl -fsSL https://github.com/cuikaipeng/kapok/releases/latest/download/install.sh | sh
  ```
- **Windows (x64 & ARM64)**: Download and run `Kapok-*-Windows-x64-Setup.exe` or `Kapok-*-Windows-arm64-Setup.exe` (native installer with Start Menu shortcut, file associations, uninstaller & built-in auto-updates).
- **Linux (x86_64 & arm64)**: Download `Kapok-*-Linux-*.deb` / `.rpm`, or run the one-line user installer above (installs into `~/.local` with desktop entry & self-update support).

---

## Quick Start

### Prerequisites

- **Go 1.27+** (no C compiler or CGO toolchain required)

### Run & Develop

```sh
git clone https://github.com/cuikaipeng/kapok.git
cd kapok

# Recommended: run with MyGo dev runner (native bundle, app icon & live reload)
go tool mygo dev

# Or run directly
go run .
```

### Test & Verify

```sh
# Run all unit, physics, encoding, and headless Native UI tests
go test -v ./...

# Static analysis
go vet ./...
```

### Cross-Compile & Package (`CGO_ENABLED=0`)

```sh
# macOS (Apple Silicon)
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -trimpath -tags mygo_noinspector -ldflags="-s -w" -o dist/kapok-darwin-arm64 .

# Windows (x64)
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -tags mygo_noinspector -ldflags="-s -w -H windowsgui" -o dist/kapok-windows-amd64.exe .

# Linux (x64)
CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -trimpath -tags mygo_noinspector -ldflags="-s -w" -o dist/kapok-linux-amd64 .

# Package native OS bundles (.app/.dmg, .exe, .deb/.AppImage) via MyGo CLI
go tool mygo build
```

---

## Project Structure

```text
kapok/
├── main.go                 # Entry point, single-instance lock, native window & menu wiring
├── mygo.json               # Native app bundle metadata & file associations
├── assets/
│   ├── icon.svg            # Paper Petal vector icon master
│   ├── icon-256.png        # Embedded runtime brand icon
│   └── fonts/              # 5 embedded open-source monospace font families
├── resources/
│   └── icon.png            # 1024×1024 transparent bundle icon
└── internal/
    ├── core/               # Pure-Go engine: 13 encodings, regexp2 search, stats, Unicode,
    │                       # outline extraction, CJK auto-spacing, transforms, Git diff, settings
    ├── theme/              # 7 unified Light + Dark UI & syntax highlighting theme families
    ├── i18n/               # Live English & Simplified Chinese localization
    └── app/                # Native GPU UI views, standalone Settings window, macOS-style
                            # elastic overscroll controller, toolbar customizer & headless UI tests
```

---

## Enabling Signed Auto-Updates for Releases

Kapok integrates `mygo.Updater` (`plugins/updater`) with automatic GitHub Releases fallback in local builds. To ship signed binary updates:

1. Generate an update signing key pair once:
   ```sh
   go tool mygo keygen
   ```
2. Add the public key under `"updates"` in `mygo.json`:
   ```json
   "updates": {
     "github": "cuikaipeng/kapok",
     "publicKey": "<contents of mygo-update.pub>"
   }
   ```
3. Build release bundles with `MYGO_UPDATER_PRIVATE_KEY` set and publish them to GitHub Releases.

---

## Acknowledgments & License

- Inspired by [CotEditor](https://github.com/coteditor/CotEditor)
- Powered by [MyGo](https://github.com/egoist/mygo), [regexp2](https://github.com/dlclark/regexp2), and `golang.org/x/text`
- Ships curated open-source fonts: JetBrains Mono, Fira Code, IBM Plex Mono, Source Code Pro, and Hack

Kapok's source code is released under the **[MIT License](LICENSE)**. Third-party dependency and bundled font licenses are detailed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
