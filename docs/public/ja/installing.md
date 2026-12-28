---
title: Locus をインストールする
description: macOS、Windows、Linux 用の Locus をダウンロードし、初めて起動します。
group: 導入
order: 2
---

[GitHub Releases](https://github.com/oneo-dev/locus/releases/latest) から最新バージョンをダウンロードします。どのシステムにも x64 版と ARM64 版があります。

| システム | 必要なもの |
| --- | --- |
| macOS | macOS 13 以降 |
| Windows | Windows 10 以降。キャンバスには [WebView2](https://developer.microsoft.com/microsoft-edge/webview2/) が必要 |
| Linux | GTK 4.14 以降。キャンバスには WebKitGTK 6.0 が必要 |

リリースは Apple や Microsoft の証明書で署名されていないため、macOS と Windows では初回起動時に許可が必要です。

## macOS

1. ディスクイメージを開き、Locus を「アプリケーション」にドラッグします。
2. Locus を開きます。アプリを検証できないという警告が表示されます。
3. 「システム設定 > プライバシーとセキュリティ」で「このまま開く」をクリックします。

## Windows

1. セットアッププログラムを実行します。
2. SmartScreen が表示されたら、「詳細情報 > 実行」を選びます。

## Linux

ダウンロードしたフォルダで、ディストリビューションに合うパッケージをインストールします。

```sh
# Debian と Ubuntu
sudo apt install ./locus*.deb

# Arch Linux
sudo pacman -U locus*.pkg.tar.gz
```

ほかのディストリビューションでは AppImage を実行します。FUSE が必要です。

```sh
chmod +x locus*.AppImage
./locus*.AppImage
```

## 次のステップ

[ライブラリを開き、最初のノートを書きます](first-note.md)。
