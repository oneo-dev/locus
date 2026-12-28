---
title: 簡介
description: Locus 是什麼、如何保存筆記，以及從哪裡開始。
order: 1
---

Locus 是一款 Markdown 筆記本，支援 macOS、Windows 和 Linux。筆記始終是普通檔案，放在你選擇的資料夾裡，這個資料夾稱為文件庫。你在 Locus 中閱讀和瀏覽筆記，用任何編輯器或 Agent 來撰寫。

每篇筆記都是一個包含 `index.md` 的資料夾，附件和子筆記就放在這個檔案旁邊：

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

## 從這裡開始

1. 在電腦上[安裝 Locus](installing.md)。
2. [打開文件庫並寫下第一篇筆記](first-note.md)。
3. 透過搜尋、連結和快速鍵[尋找和閱讀筆記](reading-notes.md)。
4. 用資料夾、屬性、圖示和 Git [整理筆記](organizing-notes.md)。

## 更進一步

| 想要 | 閱讀 |
| --- | --- |
| 在筆記中展示圖片、圖庫和檔案 | [圖片與附件](attachments.md) |
| 把筆記變成可互動的頁面 | [畫布](canvases.md) |
| 查看筆記之間的關聯 | [關聯圖譜](relation-graph.md) |
| 讓 Locus 裡的 Agent 尋找或編輯筆記 | [內建 Agent](built-in-agent.md) |
| 讓其他 Agent 找到你的筆記 | [MCP 存取](mcp.md) |
| 變更主題、語言、編輯器或匯出目錄 | [設定](settings.md) |
| 讓 Locus 保持最新 | [更新](updates.md) |

## Locus 會更動文件庫裡的什麼

Locus 沒有自己的編輯器，也不會另存一份筆記。只有在你上傳筆記圖示時，它才會寫入文件庫。當你讓內建 Agent 處理筆記時，它也可以修改其中的檔案。

歡迎在 [GitHub Issues](https://github.com/oneo-dev/locus/issues) 回報問題或提出功能建議。
