---
title: Install Locus
description: Download Locus for macOS, Windows or Linux and open it for the first time.
group: Get started
order: 2
---

Download the latest version from [GitHub Releases](https://github.com/oneo-dev/locus/releases/latest). Every system has x64 and ARM64 builds.

| System | Requires |
| --- | --- |
| macOS | macOS 13 or later |
| Windows | Windows 10 or later, with [WebView2](https://developer.microsoft.com/microsoft-edge/webview2/) for canvases |
| Linux | GTK 4.14 or later, with WebKitGTK 6.0 for canvases |

Releases are not signed with an Apple or Microsoft certificate, so macOS and Windows ask for your approval the first time.

## macOS

1. Open the disk image and drag Locus to Applications.
2. Open Locus. macOS says it cannot verify the app.
3. In System Settings > Privacy & Security, choose Open Anyway.

## Windows

1. Run the setup program.
2. If SmartScreen appears, choose More info > Run anyway.

## Linux

Install the package for your distribution from the folder you downloaded it to:

```sh
# Debian and Ubuntu
sudo apt install ./locus*.deb

# Arch Linux
sudo pacman -U locus*.pkg.tar.gz
```

On other distributions, run the AppImage. It needs FUSE:

```sh
chmod +x locus*.AppImage
./locus*.AppImage
```

## Next step

[Open a library and write your first note](first-note.md).
