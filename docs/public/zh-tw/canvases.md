---
title: 畫布
description: 把筆記變成可互動的 HTML 頁面，作為範本重複使用，並匯出。
group: 筆記
order: 7
---

畫布用你自己的 HTML 頁面取代筆記內文，例如圖表、計算機或儀表板。它直接在 Locus 中執行，不需要建置，也不需要網頁伺服器。

在 Windows 上，畫布需要 WebView2；在 Linux 上，需要 WebKitGTK 6.0。

:::tip[讓 Agent 來寫]
[內建 Agent](built-in-agent.md) 了解畫布的運作方式。描述你想要的頁面，並告訴它放在哪篇筆記中。
:::

## 建立畫布

1. 新增名為 `reading-log` 的筆記，`index.md` 中只寫屬性：

   ```markdown
   ---
   title: Reading log
   summary: Pages read this year.
   ---
   ```

2. 在筆記的資料夾中新增 `canvas/index.html`。不要寫 `<html>`、`<head>` 和 `<body>` 標籤：

   ```html
   <main class="p-6">
     <ul id="books" class="space-y-2"></ul>
     <p id="total" class="mt-4 font-bold"></p>
   </main>
   ```

3. 新增 `canvas/main.js`，它必須匯出 `main` 函式：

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

4. 選取這篇筆記，頁面會顯示在摘要下方。

Tailwind CSS 的類別無需設定即可使用。深色主題請使用 `dark:` 類別。

## 查看修改效果

儲存檔案後，已打開的畫布不會自動重新載入。請按 `Command/Ctrl+R` 或 `F5`，或重新打開筆記。

離開筆記或重新整理都會重設頁面，而且畫布無法儲存檔案。需要保留的資料請放在筆記的資料夾中。

## 重複使用畫布

另一篇筆記可以用自己的資料顯示同一個頁面。為它建立 `canvas/index.json`，取代 `index.html`：

```json
{
  "template": "locus://reading-log",
  "data": [
    { "title": "The Left Hand of Darkness", "pages": 304 }
  ]
}
```

`template` 是包含頁面的筆記的位址，`data` 是傳給 `main` 函式的內容。直接打開範本時，它收到的是 `null`，所以上面的範例會顯示自帶的書目。

## 讀取檔案和連結筆記

| 想要 | 寫法 |
| --- | --- |
| 載入 `canvas` 資料夾中的檔案 | `fetch('books.json')` |
| 載入任何筆記中的檔案 | `fetch('locus://reading-log/assets/books.json')` |
| 讀取筆記的內文 | `fetch('locus://reading-list/index.md?part=body')` |
| 連結到筆記 | `<a href="locus://reading-list">Reading list</a>` |

畫布可以從 HTTPS 位址載入圖片，在伺服器允許時也可以載入資料。指令碼、樣式和字型必須放在文件庫中。

:::caution[只打開你信任的畫布]
畫布可以讀取文件庫中的所有筆記，也可以向網際網路傳送資料。打開別人製作的畫布之前，請先檢查內容。
:::

## 匯出畫布

1. 打開筆記，等待頁面載入完成。
2. 選擇**更多操作 → 匯出畫布**。

Locus 會把 ZIP 檔案儲存到「下載項目」資料夾，或你設定的[匯出目錄](settings.md#一般)。其中包含 `canvas.html` 和頁面已載入的檔案，總計不超過 64 MiB，但不包含你在頁面中輸入的內容。

瀏覽器可能會阻止從磁碟打開的頁面執行部分功能。如果匯出的頁面是空白的，請解壓縮 ZIP 檔案，並在解壓縮後的資料夾中執行本機網頁伺服器：

```sh
python3 -m http.server
```

然後打開 `http://localhost:8000/canvas.html`。
