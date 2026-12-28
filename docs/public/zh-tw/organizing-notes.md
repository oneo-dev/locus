---
title: 整理筆記
description: 巢狀放置筆記、設定屬性和圖示、互相連結，並用 Git 追蹤變更。
group: 筆記
order: 5
---

文件庫中的資料夾就是側邊欄中的樹狀結構。在檔案管理員或編輯器中調整資料夾，就是在整理筆記。

## 巢狀放置筆記

把一篇筆記的資料夾放進另一篇筆記，它就成為子筆記：

```text
trips/
├── index.md
├── kyoto/
│   └── index.md
└── lisbon/
    └── index.md
```

外層資料夾也可以沒有 `index.md`。只要裡面有筆記，Locus 就會把它顯示為普通資料夾。

筆記依資料夾名稱排序，而不是依標題。要自訂順序，可以在資料夾名稱前加上數字，例如 `01-plan`。

## 設定屬性

屬性寫在 `index.md` 開頭的兩行 `---` 之間：

```markdown
---
title: Kyoto
summary: Five days in April.
icon: 🌸
status: booked
---
```

| 屬性 | 用途 |
| --- | --- |
| `title` | 在 Locus 中顯示的名稱；不填則使用資料夾名稱 |
| `summary` | 顯示在內文上方的簡短說明，也可被搜尋到 |
| `icon` | 顯示在標題旁的 Emoji |
| 其他屬性 | 以清單形式顯示在內文上方 |

:::caution[請寫有效的 YAML]
如果標題只有數字或日期，例如 `"2026"`，或者標題中有冒號加空格，請加上引號。只要有一篇筆記的屬性寫錯，Locus 就無法載入整個文件庫；錯誤訊息會指出需要修正的檔案。
:::

## 用圖片作為圖示

1. 選取筆記，然後選擇**更多操作 → 上傳圖示**。
2. 選擇一個 PNG 檔案。

Locus 會把圖片縮小到 64 × 64 像素以內，儲存為筆記中的 `assets/icon.png`，並設定 `icon` 屬性。

## 連結筆記

使用相對於目前筆記資料夾的路徑連結到另一篇筆記：

```markdown
See the [packing list](../packing/index.md).
```

也可以使用筆記在文件庫中的位址。選取筆記，按一下**複製引用**即可複製：

```markdown
See the [packing list](locus://trips/packing).
```

連結會打開整篇筆記。Locus 不支援連結到另一篇筆記中的某個標題。

## 移動或重新命名筆記

請移動或重新命名整個資料夾，這樣附件和子筆記會一起移動。Locus 不會改寫連結，請自行更新指向它的筆記。

## 用 Git 追蹤變更

把文件庫變成 Git 儲存庫，就能保留歷史紀錄並復原錯誤的修改：

```sh
cd path/to/library
git init
git add .
git commit -m "Start my notes"
```

之後，側邊欄會用圓點標出有未提交變更的筆記。文件庫必須是儲存庫的最上層資料夾，並且電腦上需要安裝 Git。提交之後，按 `F5` 更新圓點。

## Locus 會略過的資料夾

| 資料夾 | 原因 |
| --- | --- |
| `assets` | 存放筆記的[附件](attachments.md) |
| `canvas` | 存放筆記的[畫布](canvases.md) |
| `node_modules` | 存放安裝的套件 |
| 名稱以 `.` 開頭 | 隱藏資料夾 |
| 符號連結 | 可能指向文件庫之外 |
