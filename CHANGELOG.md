# Changelog

## 0.1.0

Initial public release of **Kapok (木棉)** — a clean, airy, cross-platform plain-text & code editor built with Go and native GPU UI (`CGO_ENABLED=0`).

### Highlights
- **Native GPU UI** for macOS (Universal), Windows (amd64), and Linux (amd64 / arm64) with zero CGO and fast cold start.
- **7 Unified Light + Dark Theme Families**: Kapok Paper (木棉宣纸), Pure White (纯净素白), Porcelain Mist (青瓷薄雾), Morning Linen (晨光亚麻), Nordic Fjord (北欧冰峡), Forest Moss (松林苔影), and Graphite Ink (墨砚灰调) — defaulting to automatic Follow System appearance.
- **Standalone Two-Column Settings Window** (`Cmd/Ctrl + ,`) with segmented Appearance & Language tabs, exclusive macOS-style drag-and-drop Titlebar Toolbar customization, and clean grouped preference cards.
- **5 Bundled Open-Source Coding Fonts**: JetBrains Mono, Fira Code, IBM Plex Mono, Source Code Pro, and Hack with live glyph specimens, plus local system monospace font discovery.
- **Serious Text & Code Editing**: 37+ syntax highlighters, 13 text encodings with incompatible-character detection, real-time Unicode Character Inspector, full PCRE-style regex find & replace (`regexp2`), live Auto-Space CJK & Latin, Split Editor, Git `HEAD` Diff View, Auto-Save, unsaved-tab close confirmation, animated sidebars, and macOS `NSScrollView`-calibrated elastic overscroll.
- **Signed Auto-Updates & Bilingual UI**: English and Simplified Chinese UI following system locale, with Ed25519-signed updates built in.
