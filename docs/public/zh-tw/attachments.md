---
title: 圖片與附件
description: 在筆記中加入圖片、圖庫和檔案。
group: 筆記
order: 6
---

把筆記的圖片和檔案放在 `index.md` 旁邊的 `assets` 資料夾中：

```text
kyoto/
├── index.md
└── assets/
    ├── garden.jpg
    ├── temple.jpg
    └── tickets.pdf
```

## 顯示圖片

```markdown
![Moss garden in the rain](assets/garden.jpg)
```

Locus 支援 PNG、JPEG 和 GIF 檔案。檔名中的空格請寫成 `%20`。

網路圖片也可以顯示。打開筆記時 Locus 會載入它們，因此圖片所在的伺服器能看到這次請求。

## 顯示圖庫

`gallery` 程式碼區塊會把圖片顯示為縮圖，按一下即可放大：

````markdown
```gallery
![Moss garden in the rain](assets/garden.jpg)
![Temple gate at dusk](assets/temple.jpg)
```
````

每張圖片都要在方括號中寫明描述，並且必須位於這篇筆記的 `assets` 資料夾中。

## 連結檔案

```markdown
[Train tickets](assets/tickets.pdf)
```

按一下連結會在檔案管理員中顯示該檔案，你可以從那裡打開它。

舊筆記中可能有 `attachments` 程式碼區塊，它會逐行列出檔案。這種寫法仍然有效，但新筆記使用一般連結即可。

## 圖片沒有顯示時

| 檢查 | 限制 |
| --- | --- |
| 位置 | 檔案在某篇筆記的 `assets` 或 `canvas` 資料夾中，而不是直接放在 `index.md` 旁邊 |
| 格式 | PNG、JPEG 或 GIF |
| 大小 | 不超過 32 MiB 和 6400 萬像素 |
| 數量 | Locus 只載入每篇筆記的前 64 張圖片 |
