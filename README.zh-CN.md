<div align="center">

<img src="assets/icon-256.png" alt="Kapok 图标" width="96" height="96" />

# Kapok（木棉）

**简洁、轻盈的跨平台原生纯文本与代码编辑器 —— 基于 Go 与原生 GPU 渲染引擎构建。**

[![Latest Release](https://img.shields.io/github/v/release/cuikaipeng/kapok?color=D8533E&label=Release)](https://github.com/cuikaipeng/kapok/releases/latest)
[![Go Version](https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Zero CGO](https://img.shields.io/badge/CGO__ENABLED-0-2E7B55)](https://go.dev/)
[![Platforms](https://img.shields.io/badge/macOS%20%7C%20Windows%20%7C%20Linux-原生%20GPU-4A5CD1)](#下载安装)
[![License: MIT](https://img.shields.io/badge/License-MIT-3B6FA8.svg)](LICENSE)

[English](README.md) · **简体中文**

</div>

---

灵感源自 [CotEditor](https://github.com/coteditor/CotEditor) 的克制与优雅，**Kapok（木棉）** 是一款完全使用纯 Go（`CGO_ENABLED=0`）实现的轻量跨平台桌面编辑器，覆盖 **macOS、Windows 与 Linux**。基于 [MyGo](https://github.com/egoist/mygo) 原生 GPU UI 引擎（直连 Metal / Direct3D 11 / OpenGL·Vulkan），告别 Electron 的沉重开销，拥有瞬时启动、极低内存占用与清透流畅的写作和阅读体验。

<p align="center">
  <img src="docs/images/kapok-paper.png" alt="Kapok 主界面 — 木棉宣纸浅色主题" width="100%" />
</p>

## 核心特性

- **原生 GPU 渲染 & 零 CGO 单文件**：无浏览器内核、无 WebView，纯 Go 交叉编译为单文件可执行程序，原生支持 60/120Hz 高刷渲染。
- **7 套一体化浅色 / 深色主题家族**：默认**跟随系统**自动切换浅色与深色模式（也可手动固定）。每套主题均内置配套的浅色与深色设计——例如选定「木棉宣纸」后，系统切入暗色时仍保持木棉宣纸一脉相承的烟墨朱红风格，而不是突兀跳到另一套主题。
- **贴近原生的桌面交互细节**：
  - 参照 Apple WebKit / AppKit `NSScrollView` 指数衰减模型打造的顶部/底部阻尼弹性回弹，边界硬朗干脆、回弹无拖泥带水。
  - 左右侧栏（文件树/大纲栏与右侧检查器）内置临界阻尼平滑开合动画，支持拖拽调宽与双击复位。
  - 支持默认开启的防抖**自动保存**（仅对已存盘文件静默生效），关闭含有未保存内容的标签页时自动弹出安全确认提示。
- **独立双栏设置窗口 & 类 macOS 工具栏拖拽自定义**：
  - 独立偏好设置窗口（`Cmd/Ctrl + ,`），采用分段 Tab 与极简分组开关卡片，实时跨窗口同步。
  - 顶栏右侧按钮支持直观的独占式拖拽自定义：下方「可用按钮」拖到上方顶栏即启用，顶栏内左右拖动带实时高亮插入线精准排序，拖回下方或拖出即隐藏（设置按钮永久固定在最右侧）。
- **内置 5 款精选开源编程字体**：开箱内置 **JetBrains Mono**、**Fira Code**、**IBM Plex Mono**、**Source Code Pro**、**Hack**，附带实时字形预览卡片，并自动扫描本机已安装的等宽字体。
- **扎实的文本与代码编辑能力**：
  - **37+ 种语法高亮**（自动识别后缀与 Shebang）、多光标编辑、软换行、不可见字符、缩进参考线、彩色嵌套括号、**双栏分屏编辑**、以及 Git `HEAD` 差异条与 **Diff 对比视图**。
  - **13 种文本编码**（`UTF-8`、`UTF-8 BOM`、`UTF-16 LE/BE`、`GB18030`、`GBK`、`Big5`、`Shift JIS`、`EUC-JP`、`ISO-2022-JP`、`EUC-KR`、`Windows-1252`、`ISO-8859-1`），支持自动探测、按指定编码重新打开，以及**不兼容字符实时检测**。
  - 光标处实时 **Unicode 字符检查器**（`U+XXXX` 码点、官方名称、Unicode 分类、UTF-8 / UTF-16 十六进制）。
  - 基于 `regexp2` 的完整正则查找与全部替换（支持前瞻、后顾断言与 `$1`/`$2` 反向引用）。
  - **中英文自动加空格（盘古之白）**：支持输入时自动隔开中英文与数字（智能避开输入法拼写态、URL 与行内代码），同时内置排序、去重、倒序、去行尾空白、JSON 格式化/压缩、Unicode NFC/NFD 规范化等快捷文本变换。
- **中英双语 & 内置更新检查**：默认跟随操作系统语言（支持 **简体中文 / English** 无重启热切换）；集成 `mygo.Updater` 与 GitHub Releases，支持自动检查更新与手动检查更新。

---

## 界面预览

### 纯净素白（类 CotEditor 风格）与开源字体实机效果

<p align="center">
  <img src="docs/images/pure-white.png" alt="Kapok 纯净素白主题 + JetBrains Mono 字体" width="100%" />
</p>

### 独立设置窗口 —— 一体化双模主题、工具栏拖拽定制与字体选择器

<table>
  <tr>
    <td width="50%">
      <img src="docs/images/settings-light.png" alt="设置窗口 — 浅色外观与主题家族" />
      <p align="center"><sub>一体化双模主题（浅色）</sub></p>
    </td>
    <td width="50%">
      <img src="docs/images/settings-dark.png" alt="设置窗口 — 自动切换配套深色" />
      <p align="center"><sub>同一主题自动切入配套深色</sub></p>
    </td>
  </tr>
  <tr>
    <td width="50%">
      <img src="docs/images/settings-toolbar.png" alt="设置窗口 — 工具栏拖拽自定义" />
      <p align="center"><sub>类 macOS 顶栏 / 可用按钮拖拽自定义</sub></p>
    </td>
    <td width="50%">
      <img src="docs/images/settings-fonts.png" alt="设置窗口 — 内置开源等宽字体选择" />
      <p align="center"><sub>内置 5 款开源等宽字体与系统字体</sub></p>
    </td>
  </tr>
</table>

---

## 7 套内置主题家族

| 主题 ID | 名称 | 浅色设计 | 深色设计 |
| :--- | :--- | :--- | :--- |
| `kapok-paper` | **木棉宣纸** | 暖白宣纸 `#FAF8F4` · 朱红 `#D8533E` | 烟墨深炭 `#191715` · 暖珊瑚 `#EE7459` |
| `pure-white` | **纯净素白** | 经典纯白 `#FFFFFF` · 系统蓝 `#006CE0` | 中性深炭 `#1E1E1E` · 亮海蓝 `#4DA3FF` |
| `porcelain-mist` | **青瓷薄雾** | 清透青白 `#F6FAFA` · 松绿 `#1D6F69` | 深海松青 `#131C1E` · 莹青 `#59C2BA` |
| `morning-linen` | **晨光亚麻** | 书页米黄 `#FCF7EE` · 陶土橙 `#BE6329` | 暖棕灯影 `#1D1813` · 琥珀橙 `#E38D4F` |
| `nordic-fjord` | **北欧冰峡** | 静谧霜雪 `#F6F8FB` · 峡湾蓝 `#3B6FA8` | 峡湾蓝灰 `#1E2430` · 冰青 `#7CC4DF` |
| `forest-moss` | **松林苔影** | 淡雾桦木 `#F6F9F6` · 森林绿 `#2E7B55` | 沉静松绿 `#1A201D` · 鼠尾草 `#70BA92` |
| `graphite-ink` | **墨砚灰调** | 瑞士纯纸 `#FAFAFC` · 靛蓝 `#4A5CD1` | 深邃青砚 `#161920` · 紫靛 `#7C8FF2` |

---

## 常用快捷键

| 快捷键 | 功能 |
| :--- | :--- |
| `Cmd/Ctrl + N` | 新建文档 |
| `Cmd/Ctrl + O` / `Cmd/Ctrl + Shift + O` | 打开文件 / 打开文件夹 |
| `Cmd/Ctrl + S` / `Cmd/Ctrl + Shift + S` | 保存 / 另存为 |
| `Cmd/Ctrl + W` | 关闭当前标签（未保存时弹出提示） |
| `Cmd/Ctrl + F` | 页内快速查找 |
| `Cmd/Ctrl + Shift + F` | 高级正则查找与替换（`regexp2`） |
| `Cmd/Ctrl + G` | 跳转到指定行 |
| `Cmd/Ctrl + Shift + P` | 命令面板 |
| `Cmd/Ctrl + \` | 开关左侧边栏（文件 / 大纲） |
| `Cmd/Ctrl + I` | 开关右侧检查器（统计 / Unicode / 编码） |
| `Cmd/Ctrl + ,` | 打开独立设置窗口 |
| `Cmd/Ctrl + =` / `-` / `0` | 放大 / 缩小 / 重置字号 |
| `Cmd/Ctrl + Shift + [` / `]` | 切换上一个 / 下一个标签页 |

---

## 下载安装

前往 **[GitHub Releases](https://github.com/cuikaipeng/kapok/releases/latest)** 下载各平台预编译包：

- **macOS（Apple Silicon / Intel 独立包，体积减半）**：按芯片下载 `Kapok-*-macOS-Apple-Silicon.dmg`（M 系列芯片）或 `Kapok-*-macOS-Intel.dmg` 拖入「应用程序」，或使用脚本自动识别芯片一键安装：
  ```sh
  curl -fsSL https://github.com/cuikaipeng/kapok/releases/latest/download/install.sh | sh
  ```
- **Windows（x64 & ARM64）**：直接下载运行原生安装程序 `Kapok-*-Windows-x64-Setup.exe` 或 `Kapok-*-Windows-arm64-Setup.exe`（支持开始菜单快捷方式、文件关联、应用卸载与内置自动更新）。
- **Linux（x86_64 & arm64）**：下载 `Kapok-*-Linux-*.deb` / `.rpm`，或直接使用上方一键脚本安装到 `~/.local`（含桌面菜单项与内置自动更新支持）。

---

## 快速开始

### 环境要求

- **Go 1.27+**（无需安装 C 编译器或 CGO 工具链）

### 运行与开发

```sh
git clone https://github.com/cuikaipeng/kapok.git
cd kapok

# 推荐：使用 MyGo 开发模式启动（自动生成带图标的原生应用包并热重载）
go tool mygo dev

# 或直接运行
go run .
```

### 运行测试

```sh
# 运行全部核心模块、物理回弹、编码检测及原生 UI 无头测试
go test -v ./...

# 静态检查
go vet ./...
```

### 跨平台构建与打包（`CGO_ENABLED=0`）

```sh
# macOS (Apple Silicon)
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -trimpath -tags mygo_noinspector -ldflags="-s -w" -o dist/kapok-darwin-arm64 .

# Windows (x64)
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -tags mygo_noinspector -ldflags="-s -w -H windowsgui" -o dist/kapok-windows-amd64.exe .

# Linux (x64)
CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -trimpath -tags mygo_noinspector -ldflags="-s -w" -o dist/kapok-linux-amd64 .

# 使用 MyGo CLI 打包原生安装包（.app/.dmg、.exe、.deb/.AppImage）
go tool mygo build
```

---

## 项目结构

```text
kapok/
├── main.go                 # 程序入口、单实例锁、原生窗口与菜单栏装配
├── mygo.json               # 应用打包元信息与文件关联声明
├── assets/
│   ├── icon.svg            # 「纸羽木棉」矢量图标源文件
│   ├── icon-256.png        # 运行时内嵌品牌图标
│   └── fonts/              # 5 套内嵌开源等宽字体
├── resources/
│   └── icon.png            # 1024×1024 透明背景应用包图标
└── internal/
    ├── core/               # 纯 Go 文本内核：13 种编码、regexp2 正则、统计、Unicode、
    │                       # 大纲提取、中英文自动加空格、文本变换、Git Diff、配置持久化
    ├── theme/              # 7 套浅色/深色一体化界面与语法高亮主题
    ├── i18n/               # 简体中文 / English 实时多语言文案
    └── app/                # 原生 GPU UI 视图、独立设置窗口、类 macOS 弹性滚动引擎、
                            # 工具栏拖拽自定义与无头 UI 自动化测试
```

---

## 为正式发布启用签名自动更新

Kapok 内置了 `mygo.Updater`（`plugins/updater`），并在开发/本地构建中自动回退到 GitHub Releases 检查。正式发布签名更新只需三步：

1. 生成一次更新签名密钥对：
   ```sh
   go tool mygo keygen
   ```
2. 将公钥写入 `mygo.json` 的 `"updates"` 字段：
   ```json
   "updates": {
     "github": "cuikaipeng/kapok",
     "publicKey": "<mygo-update.pub 内容>"
   }
   ```
3. 在设置了环境变量 `MYGO_UPDATER_PRIVATE_KEY` 的环境下构建发布包并上传至 GitHub Releases。

---

## 致谢与开源协议

- 设计灵感致敬 [CotEditor](https://github.com/coteditor/CotEditor)
- 感谢 [MyGo](https://github.com/egoist/mygo)、[regexp2](https://github.com/dlclark/regexp2) 与 `golang.org/x/text`
- 内置开源字体：JetBrains Mono、Fira Code、IBM Plex Mono、Source Code Pro、Hack

本项目源码采用 **[MIT License](LICENSE)** 开源；第三方依赖及内置字体遵循各自原始协议，详见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
