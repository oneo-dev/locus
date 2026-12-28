---
title: MCP 存取
description: 透過本機 MCP 伺服器，讓電腦上的其他 Agent 找到你的筆記。
group: Agent
order: 10
---

Locus 可以執行一個本機 MCP 伺服器，協助其他 Agent 找到你的筆記。Agent 隨後用自己的工具讀取和編輯檔案，因此它必須在同一台電腦上執行。

[內建 Agent](built-in-agent.md) 不需要這個伺服器。

## 連線

1. 在 Locus 中打開文件庫。
2. 開啟**設定 → MCP → 啟用唯讀發現**。
3. 在你的 Agent 中加入以下 Streamable HTTP 位址：

   ```text
   http://127.0.0.1:2301/mcp
   ```

Agent 使用這個伺服器時，請保持 Locus 執行。

要使用其他連接埠，請修改**連接埠**，然後按一下**套用連線設定**。**狀態**會顯示目前位址，或伺服器無法啟動的原因。

## 工具

| 工具 | 用途 |
| --- | --- |
| `list_articles` | 瀏覽資料夾中的筆記 |
| `search_articles` | 依路徑、標題、摘要或內文尋找筆記 |
| `resolve_article` | 把筆記路徑或 `locus://` 位址轉換為檔案路徑 |

這個伺服器不會修改筆記，並且只有這台電腦上的程式可以連線。它始終使用 Locus 目前打開的文件庫。

## 讓 Agent 了解筆記格式

Locus 不會在其他 Agent 中安裝任何內容。要讓你的 Agent 遵循筆記、附件和畫布的寫法，請把 [Locus 技能](../../../source/resources/skills/locus/SKILL.md)提供給它。
