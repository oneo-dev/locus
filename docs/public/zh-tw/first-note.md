---
title: 寫下第一篇筆記
description: 把一個資料夾作為文件庫打開，用任何編輯器加入筆記，然後在 Locus 中閱讀。
group: 快速開始
order: 3
---

文件庫就是存放筆記的資料夾。你可以新增一個空資料夾，也可以使用現有的資料夾。

## 打開文件庫

1. 打開 Locus，按一下**打開文件庫**。
2. 選擇資料夾。

下次啟動時，Locus 會打開同一個文件庫。要切換到其他文件庫，請按 `Command/Ctrl+O`。

## 撰寫筆記

Locus 負責顯示筆記，撰寫則交給你的編輯器。

1. 在文件庫中新增名為 `reading-list` 的資料夾。
2. 在這個資料夾中新增 `index.md` 檔案，寫入以下內容：

   ```markdown
   ---
   title: Reading list
   summary: Books to read this winter.
   ---

   - [x] Invisible Cities
   - [ ] The Left Hand of Darkness
   ```

3. 儲存檔案。側邊欄中會出現 **Reading list**，選取它即可閱讀。

編輯器每次儲存後，Locus 都會立即顯示變更。

:::note[只有包含 index.md 的資料夾才是筆記]
Locus 不會列出 `ideas.md` 這樣的單獨檔案。要把它變成筆記，請將它移到自己的資料夾中並重新命名：`ideas/index.md`。
:::

## 編輯筆記

選取筆記，然後使用右上角的按鈕：

- **編輯筆記**：在編輯器中打開 `index.md`。
- **打開所在目錄**：打開筆記所在的資料夾，你可以在裡面加入附件和子筆記。

Locus 使用系統中打開 Markdown 檔案的預設應用程式。要改用 Visual Studio Code，請[變更編輯器](settings.md#一般)。

## 下一步

- [尋找和閱讀筆記](reading-notes.md)
- [整理筆記](organizing-notes.md)
- [讓內建 Agent 替你寫筆記](built-in-agent.md)
