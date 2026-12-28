---
title: 安裝 Locus
description: 下載適用於 macOS、Windows 或 Linux 的 Locus，並完成首次啟動。
group: 快速開始
order: 2
---

從 [GitHub Releases](https://github.com/oneo-dev/locus/releases/latest) 下載最新版本。每個系統都提供 x64 和 ARM64 版本。

| 系統 | 需求 |
| --- | --- |
| macOS | macOS 13 或以上版本 |
| Windows | Windows 10 或以上版本，畫布需要 [WebView2](https://developer.microsoft.com/microsoft-edge/webview2/) |
| Linux | GTK 4.14 或以上版本，畫布需要 WebKitGTK 6.0 |

發行版本沒有 Apple 或 Microsoft 憑證簽章，因此 macOS 和 Windows 會在首次啟動時請你確認。

## macOS

1. 打開磁碟映像檔，將 Locus 拖入「應用程式」。
2. 打開 Locus，macOS 會提示無法驗證此 App。
3. 在「系統設定 > 隱私權與安全性」中按一下「強制打開」。

## Windows

1. 執行安裝程式。
2. 如果出現 SmartScreen 提示，選擇「其他資訊 > 仍要執行」。

## Linux

在下載資料夾中安裝適合你發行版的套件：

```sh
# Debian 和 Ubuntu
sudo apt install ./locus*.deb

# Arch Linux
sudo pacman -U locus*.pkg.tar.gz
```

在其他發行版上可以直接執行 AppImage，它需要 FUSE：

```sh
chmod +x locus*.AppImage
./locus*.AppImage
```

## 下一步

[打開文件庫並寫下第一篇筆記](first-note.md)。
