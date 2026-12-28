---
title: 設定
description: 變更文件庫、編輯器、主題和語言，並了解 Locus 的檔案存放在哪裡。
group: 應用程式
order: 11
---

按一下側邊欄底部的**設定**，或按 `Command/Ctrl+,`。變更會立即生效；只有 MCP 連接埠需要按一下**套用連線設定**。

## 一般

| 設定 | 用途 |
| --- | --- |
| **文件庫** | 按一下**選擇文件庫**，打開其他資料夾 |
| **編輯器** | **編輯筆記**使用的應用程式：系統中打開 Markdown 檔案的應用程式，或 Visual Studio Code |
| **匯出目錄** | 畫布的匯出位置；留空則為 `~/Downloads` |

使用 Visual Studio Code 需要它的 `code` 指令。如果**編輯筆記**出現錯誤，請在 Visual Studio Code 的命令選擇區中執行 **Shell Command: Install 'code' command in PATH**。

## 外觀

| 設定 | 用途 |
| --- | --- |
| **主題** | **淺色**、**深色**，或與電腦保持一致的**跟隨系統** |
| **語言** | 英文、簡體中文、繁體中文、日文或韓文 |

側邊欄右下角的按鈕也可以切換主題。語言只影響 Locus 的介面，不會改變你的筆記。

## 其他頁面

| 頁面 | 閱讀 |
| --- | --- |
| **關於** | [更新](updates.md) |
| **Agent** | [內建 Agent](built-in-agent.md#設定-agent) |
| **MCP** | [MCP 存取](mcp.md#連線) |

## 關閉視窗

在 macOS 上，關閉視窗後 Locus 仍會執行，MCP 存取也保持可用。按 `Command+Q` 結束。在 Windows 和 Linux 上，關閉視窗就會結束 Locus。

## Locus 的檔案存放在哪裡

除筆記以外，所有內容都在使用者主目錄的 `.locus` 資料夾中：

| 路徑 | 內容 |
| --- | --- |
| `~/.locus/settings.yaml` | 你的設定，包括 Agent 的 API 金鑰 |
| `~/.locus/state.yaml` | 上次打開的筆記、展開的資料夾和側邊欄寬度 |
| `~/.locus/agent-sessions` | 與內建 Agent 的對話紀錄 |
| `~/.locus/agent-skills` | 內建 Agent 使用的說明，每次啟動時都會取代 |

編輯 `settings.yaml` 之前請先結束 Locus。如果檔案在 Locus 執行期間被修改，Locus 不會覆寫它，而是提示你重新啟動。
