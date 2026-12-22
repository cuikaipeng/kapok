# Changelog

## 0.1.2

Instant saved-state indicator reactivity for both Manual Save and Auto-Save.

### Fixes
- **Instant Saved Indicator Sync**: Fixed a reactivity bug where `Document.Modified` did not immediately recompute on `MarkSaved()`, causing the tab's modified blue dot, sidebar dot, and window title indicator to linger after pressing `Cmd/Ctrl+S` or after Auto-Save completed until the user clicked inside the document.

## 0.1.1

Session restoration across restarts & OS reboots, plus major cross-platform memory optimizations.

### Highlights
- **Session Restoration Across Restarts & Reboots**: Kapok now atomically persists open tabs, tab order, active tab, caret & scroll positions, workspace folder, and unsaved drafts (`session.json`), restoring your exact working state on relaunch or macOS reboot instead of reverting to `Welcome.md`.
- **Clean OS Session-End Handling**: Hooks `OnBeforeQuit` (`SessionEnding`) and `OnQuit` across macOS, Windows, and Linux to flush Auto-Save and session snapshots synchronously without blocking reboot/logout.
- **Cross-Platform Memory Optimizations (macOS, Windows, Linux)**:
  - **Lazy Bundled Font Registration**: Only registers the active bundled font on startup (0 bundled fonts when using System Default), cutting unused CoreText/DirectWrite font buffer copies.
  - **Zero Duplicate Document Copies**: Removed persistent `DiskRaw` byte copies and made `DiffBase`, Split-pane `Secondary`, and `DiffState` lazily allocated on first use; switched UTF-8 / UTF-8-BOM saving to 64 KB buffered streaming (`Buffer.WriteTo`).
  - **Zero-Copy Streaming Stats & O(1) Unicode Inspect**: Implemented `io.StringWriter` streaming `core.StatsWriter` with version caching (66 B/op on a 10 MB file), 4-byte sliced Unicode inspection, Unicode encoding fast-paths, and paused reactive work when the Inspector or Outline pane is collapsed.
  - **Desktop GC & Background Page Trim**: Tuned `GOGC=50` by default and returns idle heap pages to the OS (`debug.FreeOSMemory`) after 5 seconds in the background (macOS `OnDidResignActive` + Windows/Linux `OnBlur`/`OnFocus`) and when closing large files.

## 0.1.0

Initial public release of **Kapok (木棉)** — a clean, airy, cross-platform plain-text & code editor built with Go and native GPU UI (`CGO_ENABLED=0`).

### Highlights
- **Native GPU UI** for macOS (Universal), Windows (amd64), and Linux (amd64 / arm64) with zero CGO and fast cold start.
- **7 Unified Light + Dark Theme Families**: Kapok Paper (木棉宣纸), Pure White (纯净素白), Porcelain Mist (青瓷薄雾), Morning Linen (晨光亚麻), Nordic Fjord (北欧冰峡), Forest Moss (松林苔影), and Graphite Ink (墨砚灰调) — defaulting to automatic Follow System appearance.
- **Standalone Two-Column Settings Window** (`Cmd/Ctrl + ,`) with segmented Appearance & Language tabs, exclusive macOS-style drag-and-drop Titlebar Toolbar customization, and clean grouped preference cards.
- **5 Bundled Open-Source Coding Fonts**: JetBrains Mono, Fira Code, IBM Plex Mono, Source Code Pro, and Hack with live glyph specimens, plus local system monospace font discovery.
- **Serious Text & Code Editing**: 37+ syntax highlighters, 13 text encodings with incompatible-character detection, real-time Unicode Character Inspector, full PCRE-style regex find & replace (`regexp2`), live Auto-Space CJK & Latin, Split Editor, Git `HEAD` Diff View, Auto-Save, unsaved-tab close confirmation, animated sidebars, and macOS `NSScrollView`-calibrated elastic overscroll.
- **Signed Auto-Updates & Bilingual UI**: English and Simplified Chinese UI following system locale, with Ed25519-signed updates built in.
