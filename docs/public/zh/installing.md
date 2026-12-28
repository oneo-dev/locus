---
title: 安装 Locus
description: 下载适用于 macOS、Windows 或 Linux 的 Locus，并完成首次启动。
group: 快速开始
order: 2
---

从 [GitHub Releases](https://github.com/oneo-dev/locus/releases/latest) 下载最新版本。每个系统都提供 x64 和 ARM64 版本。

| 系统 | 要求 |
| --- | --- |
| macOS | macOS 13 或更高版本 |
| Windows | Windows 10 或更高版本，画布需要 [WebView2](https://developer.microsoft.com/microsoft-edge/webview2/) |
| Linux | GTK 4.14 或更高版本，画布需要 WebKitGTK 6.0 |

发布版本没有 Apple 或 Microsoft 证书签名，因此 macOS 和 Windows 会在首次启动时请你确认。

## macOS

1. 打开磁盘映像，将 Locus 拖入“应用程序”。
2. 打开 Locus，macOS 会提示无法验证此 App。
3. 在“系统设置 > 隐私与安全性”中点击“仍要打开”。

## Windows

1. 运行安装程序。
2. 如果出现 SmartScreen 提示，选择“更多信息 > 仍要运行”。

## Linux

在下载目录中安装适合你发行版的软件包：

```sh
# Debian 和 Ubuntu
sudo apt install ./locus*.deb

# Arch Linux
sudo pacman -U locus*.pkg.tar.gz
```

在其他发行版上可以直接运行 AppImage，它需要 FUSE：

```sh
chmod +x locus*.AppImage
./locus*.AppImage
```

## 下一步

[打开文档库并写下第一篇笔记](first-note.md)。
