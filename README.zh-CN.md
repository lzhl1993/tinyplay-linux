# TinyPlay

> 把闲置的 Windows 小主机、笔记本或 Mac mini 变成轻量级客厅影音播放器，用手机轻松遥控。

[English](README.md) · **[查看 TinyPlay 静态介绍页](https://yanghanqing.github.io/tinyplay/)**

TinyPlay 是为闲置 Windows 小主机、笔记本和 Mac mini 打造的轻量级客厅影音播放器。把电脑接上电视，它就变成一台由手机遥控、以 mpv 为播放内核的播放终端。

这类硬件的性能通常远超电视盒子，但用键盘鼠标操作电视不够自然，传统遥控器也不适合文字搜索和精确拖动进度条。

TinyPlay 的思路是：**让硬件负责播放，让手机负责交互。**

<p align="center">
  <img src="docs/public/hero.jpg" alt="手机控制连接电视的电脑播放内容" width="760">
</p>

## 功能亮点

* **手机浏览器遥控** — 扫码即用，无需安装 App
* **网页浏览器** — 无需键盘鼠标，也能在电视上浏览哔哩哔哩、爱奇艺、优酷、腾讯视频和抖音等常见流媒体网站
* **媒体服务器** — 连接 Emby、Jellyfin 或 Plex，支持海报墙、选集、搜索和续播
* **文件浏览** — 浏览 SMB、WebDAV 共享文件夹或本地目录，找到文件即可播放
* **直播源** — 接入 IPTV 频道列表，支持收藏和最近观看
* **DLNA 投屏** — 局域网内的其他应用可直接投屏，手机遥控器仍可暂停、继续和跳转
* **多服务器** — 同时挂载多个媒体源，随时切换
* **跨平台** — 支持 Windows 和 macOS，包括 Apple Silicon 与 Intel；另有 [Apple TV 版](https://apps.apple.com/app/tinyplay-video-remote/id6788041703)
* **mpv 内核** — 支持 MKV、HDR、杜比视界（Dolby Vision）、TrueHD 和 PGS 字幕等常见影音格式

## 界面一览

<p align="center">
  <img src="docs/public/screenshot-library.png" alt="TinyPlay 手机媒体库界面" height="320">
  <img src="docs/public/screenshot-online-video.png" alt="手机控制电脑端网页视频" height="320">
</p>

## 下载

前往 [GitHub Releases](../../releases/latest) 下载最新版本。

* **Windows x86-64** — 运行 `TinyPlay-Setup-x64.exe`。安装器会创建开始菜单和桌面快捷方式，并在完成后启动 TinyPlay。以后安装新版本时，它会识别已有安装、自动关闭 TinyPlay 并原位升级，保留你的设置。Windows 版本目前尚未签名，系统可能显示 SmartScreen 警告。
* **macOS** — 同时提供 Apple Silicon（`TinyPlay-macos-arm64.dmg`）和 Intel（`TinyPlay-macos-intel.dmg`）版本。打开 DMG，将 TinyPlay 拖入“应用程序”文件夹。
* **Linux（Ubuntu，第三方构建）** — 可前往 [tinyplay-linux Releases](https://github.com/lzhl1993/tinyplay-linux/releases/latest) 下载 `.deb` 安装包或独立二进制，详见下方 [Linux 版本](#linux-版本ubuntu--debian)。

手机与运行 TinyPlay 的电脑需要连接到同一个局域网。

### 系统要求

| 系统 | 状态 |
| --- | --- |
| Windows 10（1607）及以上，64 位 | 开箱即用 |
| macOS 14 及以上（Apple Silicon 或 Intel） | 开箱即用 |
| macOS 12 - 13 | 可用，但需自行安装 mpv（见下） |
| Ubuntu / Debian amd64 | 第三方构建，需系统安装 mpv（见下） |

**macOS 12 与 13。** TinyPlay 本身可以运行，但 DMG 内置的 mpv 播放器是针对 macOS 14
及以上构建的，这些系统会拒绝启动它。自行安装 mpv 后，TinyPlay 会自动使用它：

1. 从 [mpv.io](https://mpv.io/installation/) 下载 macOS 版 mpv（下载得到的是
   `mpv.app`；在 Apple Silicon 上该构建通过 Rosetta 运行）。
2. 将 `mpv.app` 拖入**“应用程序”**文件夹。
3. 重新启动 TinyPlay。它会在 `/Applications`、你的个人 `~/Applications` 以及常见的
   Homebrew 位置查找 mpv，无需任何配置。如果你把 mpv 放在别处，可在菜单栏
   **“高级设置 → 自定义 MPV 播放器”** 中指定。

## Linux 版本（Ubuntu / Debian）

上游 Linux 版本以无头方式运行（只有 HTTP 服务与手机遥控页面，没有原生桌面窗口或托盘）。本仓库的 [tinyplay-linux](https://github.com/lzhl1993/tinyplay-linux) 在原版基础上补充了以下 Linux 使用改进：

* **更准确的局域网地址** — 优先选择物理网卡上的私有 IPv4 地址，避免运行 Clash / Mihomo 等代理 TUN 时误把 `198.18.x.x` 显示成手机访问地址。
* **双击启动自动打开二维码页面** — 从应用菜单启动时会同时用默认浏览器打开本机二维码/配对页面。
* **可直接安装的 DEB 包** — 自动安装 `tinyplay` 命令、应用菜单入口和图标。

### 安装

从 [Releases](https://github.com/lzhl1993/tinyplay-linux/releases/latest) 下载 `.deb` 后执行：

```bash
sudo apt install ./tinyplay_*.deb
```

安装包会声明依赖并处理 `mpv`、音量控制工具和 `xdg-utils`（用于打开浏览器）。也可以直接使用 Release 中的独立二进制 `tvremote`：

```bash
chmod +x tvremote
./tvremote
```

### 启动与配对

**方式一：应用菜单双击 TinyPlay（推荐）**

1. 在应用菜单中双击 **TinyPlay**，会打开一个终端窗口显示运行日志。
2. 程序启动本地服务后，会自动在默认浏览器打开：
   ```
   http://127.0.0.1:1980/desktop
   ```
   端口被占用时会自动改用其他端口，具体以终端日志为准。
3. 页面上会显示配对二维码和待确认的配对请求。**用手机相机扫描二维码即可直接配对，无需再确认**；如果手机已经手动输入地址发起配对，也可以在该页面看到验证码并点击批准。
4. 手机访问终端日志里打印的局域网地址（例如 `http://192.168.1.16:1980`）即可使用。手机和电脑需要处于同一局域网。

**方式二：命令行运行**

```bash
tinyplay
```

或使用独立二进制 `./tvremote`。程序会在终端打印手机访问地址，例如：

```
TinyPlay ready; phone URL: http://192.168.1.16:1980
```

电脑上需要打开二维码/配对页面时，请在浏览器访问 `http://127.0.0.1:1980/desktop`。**不要用局域网 IP 打开 `/desktop` 或 `/desktop/qr.png`**：二维码和配对确认包含配对密钥，因此只允许本机回环地址访问，使用局域网 IP 会返回 `403 loopback only`，二维码也无法显示。

如果手机已进入“等待电脑确认”的界面而电脑上没有打开二维码页面，可以在电脑终端执行以下命令批准请求：

```bash
NONCE=$(curl -s http://127.0.0.1:1980/desktop/pairing \
  | python3 -c 'import sys,json; print(json.load(sys.stdin)["pending"]["nonce"])')

curl -s -X POST -H 'Content-Type: application/json' \
  -d "{\"nonce\":\"$NONCE\"}" \
  http://127.0.0.1:1980/desktop/pairing/approve
```

返回 `{"ok":true}` 后，手机端会自动完成配对。验证码有效期约 2 分钟，过期需要在手机上重新发起。

### Linux 版注意事项

* Linux 版没有托盘和原生窗口，终端窗口会一直显示日志；关闭终端或按 `Ctrl+C` 即停止 TinyPlay。
* Linux 版不会捆绑 mpv，请确保系统已安装 `mpv`（`sudo apt install mpv`）。
* 播放 Dolby Vision / HDR 视频时，最终效果取决于显卡、驱动、系统 HDR 支持和 mpv 配置，能解码不代表一定能正确输出杜比视界。
* 如果安装了代理或 VPN 的 TUN 网卡，本构建会跳过这类虚拟接口，优先使用物理网卡的局域网地址；如有多个物理网卡，请以终端打印的地址为准。
* 手动在终端运行 `tinyplay` 时不会自动打开浏览器；只有从应用菜单或使用 `TINYPLAY_OPEN_BROWSER=1 tinyplay` 启动时才会自动打开二维码页面。

### 从源码构建 Linux 版

需要 Go 1.22 及以上版本：

```bash
go build -ldflags "-X main.version=dev-linux" -o tvremote ./cmd/tvremote
```

打包 DEB 可使用 `dpkg-deb --build`，将二进制安装到 `/usr/bin/tinyplay`，并附带应用菜单 `.desktop` 文件和图标即可。

## 使用指南

产品截图、功能说明、使用流程和完整的客厅播放器选购指南，请查看：

**[TinyPlay 静态介绍页](https://yanghanqing.github.io/tinyplay/)**

## TinyPlay 与 Kodi

Kodi 适合想把电视深度定制成全能媒体中心的人；TinyPlay 更适合想少配置、用手机遥控、快速播放视频的人。

**TinyPlay 更适合你，如果你：**

* 💡 只想快速搭起来，不想配置太多
* 📱 习惯用手机控制，也不想额外安装 App
* 🎬 主要用于播放视频，不需要复杂的媒体库分类
* 🔧 看重轻量级和开箱即用

一句话：**Kodi = 全能媒体中心；TinyPlay = 轻量级电脑电视盒子 + 手机遥控器。**

## 开源协议

TinyPlay 基于 [GPL-3.0 协议](LICENSE) 开源。捆绑的第三方组件遵循各自的许可证，详见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
