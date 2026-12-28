---
title: 소개
description: Locus가 무엇이고 노트를 어떻게 보관하는지, 어디서 시작하면 되는지 알아봅니다.
order: 1
---

Locus는 macOS, Windows, Linux에서 쓰는 Markdown 노트 앱입니다. 노트는 직접 고른 폴더 안에 일반 파일로 남으며, 이 폴더를 라이브러리라고 부릅니다. 노트를 읽고 둘러보는 일은 Locus에서 하고, 쓰는 일은 원하는 편집기나 Agent로 합니다.

각 노트는 `index.md` 파일이 있는 폴더입니다. 첨부 파일과 하위 노트는 이 파일 옆에 둡니다.

```text
Notes/
├── reading-list/
│   └── index.md
└── trips/
    ├── index.md
    ├── assets/
    │   └── map.png
    └── kyoto/
        └── index.md
```

## 여기서 시작하기

1. 컴퓨터에 [Locus를 설치합니다](installing.md).
2. [라이브러리를 열고 첫 노트를 씁니다](first-note.md).
3. 검색, 링크, 키보드 단축키로 [노트를 찾아 읽습니다](reading-notes.md).
4. 폴더, 속성, 아이콘, Git으로 [노트를 정리합니다](organizing-notes.md).

## 더 활용하기

| 하고 싶은 일 | 읽을 문서 |
| --- | --- |
| 노트에 그림, 갤러리, 파일 보여 주기 | [이미지와 첨부 파일](attachments.md) |
| 노트를 상호작용하는 페이지로 만들기 | [캔버스](canvases.md) |
| 노트가 어떻게 연결되는지 보기 | [관계 그래프](relation-graph.md) |
| Locus 안의 Agent에게 노트 찾기나 편집 맡기기 | [내장 Agent](built-in-agent.md) |
| 다른 Agent가 노트를 찾게 하기 | [MCP 접근](mcp.md) |
| 테마, 언어, 편집기, 내보내기 폴더 바꾸기 | [설정](settings.md) |
| Locus를 최신 상태로 유지하기 | [업데이트](updates.md) |

## Locus가 라이브러리에서 바꾸는 것

Locus에는 자체 편집기가 없고 노트 사본도 만들지 않습니다. Locus가 라이브러리에 쓰는 경우는 노트 아이콘을 업로드할 때뿐입니다. 내장 Agent에게 노트 작업을 맡기면 Agent도 그 안의 파일을 바꿀 수 있습니다.

버그 신고와 기능 제안은 [GitHub Issues](https://github.com/oneo-dev/locus/issues)에 남겨 주세요.
