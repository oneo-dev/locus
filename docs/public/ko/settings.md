---
title: 설정
description: 라이브러리, 편집기, 테마, 언어를 바꾸고 Locus가 파일을 보관하는 위치를 알아봅니다.
group: 앱
order: 11
---

사이드바 아래쪽의 **설정**을 클릭하거나 `Command/Ctrl+,`를 누릅니다. 변경 사항은 바로 적용됩니다. 단, MCP 포트는 **연결 적용**을 클릭해야 적용됩니다.

## 일반

| 설정 | 용도 |
| --- | --- |
| **라이브러리** | **라이브러리 선택**을 클릭해 다른 폴더 열기 |
| **편집기** | **노트 편집**으로 여는 앱. 시스템에서 Markdown 파일을 여는 앱 또는 Visual Studio Code |
| **내보내기 폴더** | 캔버스를 내보낼 위치. 비워 두면 `~/Downloads` |

Visual Studio Code를 쓰려면 `code` 명령이 필요합니다. **노트 편집**에서 오류가 나면 Visual Studio Code의 명령 팔레트에서 **Shell Command: Install 'code' command in PATH**를 실행하세요.

## 모양

| 설정 | 용도 |
| --- | --- |
| **테마** | **라이트**, **다크** 또는 컴퓨터 설정을 따르는 **시스템 따름** |
| **언어** | 영어, 중국어 간체, 중국어 번체, 일본어 또는 한국어 |

사이드바 오른쪽 아래의 버튼으로도 테마를 바꿀 수 있습니다. 언어는 Locus 화면에만 적용되며 노트는 바뀌지 않습니다.

## 다른 페이지

| 페이지 | 읽을 문서 |
| --- | --- |
| **정보** | [업데이트](updates.md) |
| **Agent** | [내장 Agent](built-in-agent.md#agent-설정하기) |
| **MCP** | [MCP 접근](mcp.md#연결하기) |

## 창 닫기

macOS에서는 창을 닫아도 Locus가 계속 실행되어 MCP 접근을 쓸 수 있습니다. 종료하려면 `Command+Q`를 누릅니다. Windows와 Linux에서는 창을 닫으면 Locus가 종료됩니다.

## Locus가 파일을 보관하는 위치

노트를 뺀 모든 것은 홈 폴더의 `.locus` 폴더에 있습니다.

| 경로 | 내용 |
| --- | --- |
| `~/.locus/settings.yaml` | Agent의 API 키를 포함한 설정 |
| `~/.locus/state.yaml` | 마지막으로 연 노트, 펼친 폴더, 사이드바 너비 |
| `~/.locus/agent-sessions` | 내장 Agent와 나눈 대화 기록 |
| `~/.locus/agent-skills` | 내장 Agent용 지침. Agent가 시작될 때마다 교체됨 |

`settings.yaml`을 편집하기 전에 Locus를 종료하세요. Locus가 실행되는 동안 파일이 바뀌면 Locus는 덮어쓰지 않고 다시 시작하라고 알립니다.
