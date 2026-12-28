---
title: 첫 노트 쓰기
description: 폴더를 라이브러리로 열고, 원하는 편집기로 노트를 추가해 Locus에서 읽습니다.
group: 시작하기
order: 3
---

라이브러리는 노트를 담는 폴더입니다. 빈 폴더를 새로 만들어도 되고, 이미 있는 폴더를 써도 됩니다.

## 라이브러리 열기

1. Locus를 열고 **라이브러리 열기**를 클릭합니다.
2. 폴더를 선택합니다.

다음에 실행하면 같은 라이브러리가 열립니다. 다른 라이브러리로 바꾸려면 `Command/Ctrl+O`를 누릅니다.

## 노트 쓰기

Locus는 노트를 보여 주는 앱입니다. 쓰는 일은 편집기에서 합니다.

1. 라이브러리에 `reading-list`라는 폴더를 만듭니다.
2. 그 폴더에 `index.md` 파일을 만들고 다음 내용을 넣습니다.

   ```markdown
   ---
   title: Reading list
   summary: Books to read this winter.
   ---

   - [x] Invisible Cities
   - [ ] The Left Hand of Darkness
   ```

3. 파일을 저장합니다. 사이드바에 **Reading list**가 나타나면 선택해서 읽습니다.

편집기에서 저장한 변경 사항은 곧바로 Locus에 나타납니다.

:::note[index.md가 있는 폴더만 노트입니다]
`ideas.md`처럼 따로 있는 파일은 Locus에 나타나지 않습니다. 노트로 만들려면 별도의 폴더로 옮기고 이름을 `ideas/index.md`로 바꾸세요.
:::

## 노트 편집하기

노트를 선택한 다음 오른쪽 위의 버튼을 사용합니다.

- **노트 편집**은 편집기에서 `index.md`를 엽니다.
- **폴더 열기**는 노트의 폴더를 엽니다. 여기에 첨부 파일과 하위 노트를 추가할 수 있습니다.

Locus는 시스템에서 Markdown 파일을 여는 기본 앱을 사용합니다. Visual Studio Code를 쓰려면 [편집기를 바꾸세요](settings.md#일반).

## 다음 단계

- [노트 찾기와 읽기](reading-notes.md)
- [노트 정리하기](organizing-notes.md)
- [내장 Agent에게 노트 작성 맡기기](built-in-agent.md)
