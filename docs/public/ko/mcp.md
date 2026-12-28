---
title: MCP 접근
description: 로컬 MCP 서버를 통해 컴퓨터의 다른 Agent가 노트를 찾게 합니다.
group: Agent
order: 10
---

Locus는 다른 Agent가 노트를 찾도록 돕는 로컬 MCP 서버를 실행할 수 있습니다. 파일을 읽고 편집하는 일은 Agent가 자체 도구로 하므로 Agent는 같은 컴퓨터에서 실행되어야 합니다.

[내장 Agent](built-in-agent.md)에는 이 서버가 필요 없습니다.

## 연결하기

1. Locus에서 라이브러리를 엽니다.
2. **설정 → MCP → 읽기 전용 탐색 사용**을 켭니다.
3. 다음 Streamable HTTP 주소를 Agent에 추가합니다.

   ```text
   http://127.0.0.1:2301/mcp
   ```

Agent가 서버를 사용하는 동안에는 Locus를 켜 두세요.

다른 포트를 쓰려면 **포트**를 바꾸고 **연결 적용**을 클릭합니다. **상태**에는 현재 주소나 서버를 시작하지 못한 이유가 표시됩니다.

## 도구

| 도구 | 용도 |
| --- | --- |
| `list_articles` | 폴더 안의 노트 둘러보기 |
| `search_articles` | 경로, 제목, 요약, 본문으로 노트 찾기 |
| `resolve_article` | 노트 경로나 `locus://` 주소를 파일 경로로 바꾸기 |

이 서버는 노트를 바꾸지 않으며, 같은 컴퓨터의 프로그램만 연결할 수 있습니다. 항상 Locus에 열려 있는 라이브러리를 제공합니다.

## Agent에게 노트 형식 알려 주기

Locus는 다른 Agent에 아무것도 설치하지 않습니다. 노트, 첨부 파일, 캔버스의 작성 규칙을 따르게 하려면 [Locus 스킬](../../../source/resources/skills/locus/SKILL.md)을 Agent에게 제공하세요.
