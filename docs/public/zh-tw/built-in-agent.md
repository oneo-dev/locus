---
title: 內建 Agent
description: 連接 AI 模型，讓它尋找、解釋和編輯你的筆記。
group: Agent
order: 9
---

內建 Agent 在筆記旁邊的面板中工作，處理目前打開的文件庫。它使用你提供的 AI 模型，支援任何相容 OpenAI Chat Completions 的 API。

## 設定 Agent

1. 打開**設定 → Agent**。
2. 填寫服務商提供的 **API 金鑰**和**模型**。
3. 如果你使用的不是 OpenAI，請填寫對應的 **API 位址**。預設位址是 `https://api.openai.com/v1`。

請選擇支援工具呼叫的模型，Agent 需要用工具讀取筆記。如果本機服務不需要金鑰，隨意填寫一段文字即可。

:::caution[金鑰以明文儲存]
Locus 把 API 金鑰儲存在 `~/.locus/settings.yaml` 中。請不要分享這個檔案。
:::

## 詢問筆記內容

1. 按 `Command/Ctrl+Shift+A`，或按一下右上角的 **Agent**。
2. 輸入請求，然後按 `Enter`。`Shift+Enter` 可以換行。

例如：

- 哪些筆記提到了京都之行？
- 總結 `projects` 裡我還沒完成的筆記。
- 為閱讀清單上的每本書新增一篇筆記。
- 把預算筆記變成帶圖表的畫布。

按一下**停止**可以中斷正在產生的回答。Agent 儲存修改後，Locus 會立即顯示。

Agent 已經知道 Locus 的筆記、附件和畫布該怎麼寫。如果想讓它遵循你自己的規則，請把規則寫進一篇筆記，並在請求中提到這篇筆記。

## 重新開始

**新增對話**會清空面板並重新開始。切換文件庫或結束 Locus 時，對話也會結束。之後無法再次打開它，但紀錄會保留在 `~/.locus/agent-sessions` 中。

## 了解它的權限

:::caution[Agent 以你的權限執行操作]
Agent 能以你的使用者權限執行 Shell 指令並修改檔案，而且不會事先詢問。它的操作範圍不限於文件庫。
:::

- [用 Git 管理文件庫](organizing-notes.md#用-git-追蹤變更)，方便檢查和復原它的修改。
- 你的請求，以及 Agent 為了回答而讀取的筆記，都會傳送到你設定的 API。在你傳送第一則訊息之前，不會傳送任何內容。

如果想使用你已有的 Agent，請設定 [MCP 存取](mcp.md)。
