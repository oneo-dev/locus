---
title: Locus 설치
description: macOS, Windows, Linux용 Locus를 내려받아 처음 실행합니다.
group: 시작하기
order: 2
---

[GitHub Releases](https://github.com/oneo-dev/locus/releases/latest)에서 최신 버전을 내려받습니다. 모든 시스템에 x64와 ARM64 빌드가 있습니다.

| 시스템 | 필요한 것 |
| --- | --- |
| macOS | macOS 13 이상 |
| Windows | Windows 10 이상, 캔버스에는 [WebView2](https://developer.microsoft.com/microsoft-edge/webview2/) 필요 |
| Linux | GTK 4.14 이상, 캔버스에는 WebKitGTK 6.0 필요 |

릴리스는 Apple이나 Microsoft 인증서로 서명되지 않았으므로 macOS와 Windows에서는 처음 실행할 때 허용해야 합니다.

## macOS

1. 디스크 이미지를 열고 Locus를 '응용 프로그램'으로 드래그합니다.
2. Locus를 엽니다. macOS가 앱을 확인할 수 없다고 알립니다.
3. '시스템 설정 > 개인정보 보호 및 보안'에서 '그래도 열기'를 클릭합니다.

## Windows

1. 설치 프로그램을 실행합니다.
2. SmartScreen이 나타나면 '추가 정보 > 실행'을 선택합니다.

## Linux

내려받은 폴더에서 배포판에 맞는 패키지를 설치합니다.

```sh
# Debian 및 Ubuntu
sudo apt install ./locus*.deb

# Arch Linux
sudo pacman -U locus*.pkg.tar.gz
```

다른 배포판에서는 AppImage를 실행합니다. FUSE가 필요합니다.

```sh
chmod +x locus*.AppImage
./locus*.AppImage
```

## 다음 단계

[라이브러리를 열고 첫 노트를 씁니다](first-note.md).
