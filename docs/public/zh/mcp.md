---
title: MCP 接入
description: 通过本地 MCP 服务，让电脑上的其他 Agent 找到你的笔记。
group: Agent
order: 10
---

Locus 可以运行一个本地 MCP 服务，帮助其他 Agent 找到你的笔记。Agent 随后用自己的工具读取和编辑文件，因此它必须运行在同一台电脑上。

[内置 Agent](built-in-agent.md) 不需要这个服务。

## 连接

1. 在 Locus 中打开文档库。
2. 打开**设置 → MCP → 启用只读发现**。
3. 在你的 Agent 中添加以下 Streamable HTTP 地址：

   ```text
   http://127.0.0.1:2301/mcp
   ```

Agent 使用这个服务时，请保持 Locus 运行。

要使用其他端口，请修改**端口**，然后点击**应用连接设置**。**状态**会显示当前地址，或服务无法启动的原因。

## 工具

| 工具 | 用途 |
| --- | --- |
| `list_articles` | 浏览文件夹中的笔记 |
| `search_articles` | 按路径、标题、摘要或正文查找笔记 |
| `resolve_article` | 把笔记路径或 `locus://` 地址转换为文件路径 |

这个服务不会修改笔记，并且只有这台电脑上的程序可以连接。它始终使用 Locus 当前打开的文档库。

## 让 Agent 了解笔记格式

Locus 不会在其他 Agent 中安装任何内容。要让你的 Agent 遵循笔记、附件和画布的写法，请把 [Locus 技能](../../../source/resources/skills/locus/SKILL.md)提供给它。
