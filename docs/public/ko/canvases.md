---
title: 캔버스
description: 노트를 상호작용하는 HTML 페이지로 만들고, 템플릿으로 재사용하고, 내보냅니다.
group: 노트
order: 7
---

캔버스는 노트의 본문 대신 차트, 계산기, 대시보드 같은 직접 만든 HTML 페이지를 보여 줍니다. Locus 안에서 실행되며 빌드 과정이나 웹 서버가 필요 없습니다.

캔버스를 쓰려면 Windows에서는 WebView2, Linux에서는 WebKitGTK 6.0이 필요합니다.

:::tip[Agent에게 맡기세요]
[내장 Agent](built-in-agent.md)는 캔버스의 동작 방식을 알고 있습니다. 원하는 페이지를 설명하고 어느 노트에 넣을지 알려 주세요.
:::

## 캔버스 만들기

1. `reading-log`라는 노트를 만들고 `index.md`에는 속성만 씁니다.

   ```markdown
   ---
   title: Reading log
   summary: Pages read this year.
   ---
   ```

2. 노트의 폴더에 `canvas/index.html`을 만듭니다. `<html>`, `<head>`, `<body>` 태그는 쓰지 않습니다.

   ```html
   <main class="p-6">
     <ul id="books" class="space-y-2"></ul>
     <p id="total" class="mt-4 font-bold"></p>
   </main>
   ```

3. `canvas/main.js`를 만듭니다. 이 파일은 반드시 `main` 함수를 내보내야 합니다.

   ```js
   export async function main(data) {
     const books = data ?? [
       { title: 'Invisible Cities', pages: 165 },
       { title: 'Walden', pages: 352 },
     ];
     const list = document.getElementById('books');
     for (const book of books) {
       const item = document.createElement('li');
       item.textContent = `${book.title}: ${book.pages}`;
       list.append(item);
     }
     const total = books.reduce((sum, book) => sum + book.pages, 0);
     document.getElementById('total').textContent = total;
   }
   ```

4. 노트를 선택합니다. 요약 아래에 페이지가 나타납니다.

Tailwind CSS 클래스는 설정 없이 쓸 수 있습니다. 다크 테마에는 `dark:` 클래스를 사용하세요.

## 변경 사항 확인하기

열려 있는 캔버스는 파일을 저장해도 다시 불러오지 않습니다. `Command/Ctrl+R` 또는 `F5`를 누르거나 노트를 다시 여세요.

노트를 떠나거나 새로 고치면 페이지가 처음 상태로 돌아가며, 캔버스는 파일을 저장할 수 없습니다. 남겨야 할 데이터는 노트의 폴더에 두세요.

## 캔버스 재사용하기

다른 노트에서 같은 페이지를 다른 데이터로 보여 줄 수 있습니다. 그 노트에는 `index.html` 대신 `canvas/index.json`을 만듭니다.

```json
{
  "template": "locus://reading-log",
  "data": [
    { "title": "The Left Hand of Darkness", "pages": 304 }
  ]
}
```

`template`은 페이지가 있는 노트의 주소이고, `data`는 `main` 함수가 받는 값입니다. 템플릿을 직접 열면 `null`을 받으므로 위 예제는 견본 책 목록을 보여 줍니다.

## 파일 읽기와 노트 링크하기

| 하고 싶은 일 | 쓰는 방법 |
| --- | --- |
| `canvas` 폴더의 파일 불러오기 | `fetch('books.json')` |
| 아무 노트의 파일 불러오기 | `fetch('locus://reading-log/assets/books.json')` |
| 노트의 본문 읽기 | `fetch('locus://reading-list/index.md?part=body')` |
| 노트로 링크하기 | `<a href="locus://reading-list">Reading list</a>` |

캔버스는 HTTPS 주소에서 이미지를 불러올 수 있고, 서버가 허용하면 데이터도 불러올 수 있습니다. 스크립트, 스타일, 글꼴은 라이브러리 안에 있어야 합니다.

:::caution[신뢰하는 캔버스만 여세요]
캔버스는 라이브러리의 모든 노트를 읽고 인터넷으로 데이터를 보낼 수 있습니다. 다른 사람이 만든 캔버스는 열기 전에 내용을 확인하세요.
:::

## 캔버스 내보내기

1. 노트를 열고 페이지를 모두 불러올 때까지 기다립니다.
2. **기타 동작 → 캔버스 내보내기**를 선택합니다.

Locus는 ZIP 파일을 다운로드 폴더나 직접 설정한 [내보내기 폴더](settings.md#일반)에 저장합니다. 여기에는 `canvas.html`과 페이지가 불러온 파일이 최대 64 MiB까지 들어가며, 페이지에 입력한 내용은 들어가지 않습니다.

디스크에서 연 페이지는 브라우저가 일부 기능을 막을 수 있습니다. 내보낸 페이지가 비어 있으면 ZIP 파일의 압축을 풀고 그 폴더에서 로컬 웹 서버를 실행하세요.

```sh
python3 -m http.server
```

그런 다음 `http://localhost:8000/canvas.html`을 엽니다.
