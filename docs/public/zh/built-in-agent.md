---
title: 内置 Agent
description: 连接 AI 模型，让它查找、解释和编辑你的笔记。
group: Agent
order: 9
---

内置 Agent 在笔记旁边的面板中工作，处理当前打开的文档库。它使用你提供的 AI 模型，支持任何兼容 OpenAI Chat Completions 的 API。

## 设置 Agent

1. 打开**设置 → Agent**。
2. 填写服务商提供的 **API 密钥**和**模型**。
3. 如果你使用的不是 OpenAI，请填写对应的 **API 地址**。默认地址是 `https://api.openai.com/v1`。

请选择支持工具调用的模型，Agent 需要用工具读取笔记。如果本地服务不需要密钥，随意填写一段文字即可。

:::caution[密钥以明文保存]
Locus 把 API 密钥保存在 `~/.locus/settings.yaml` 中。请不要分享这个文件。
:::

## 询问笔记内容

1. 按 `Command/Ctrl+Shift+A`，或点击右上角的 **Agent**。
2. 输入请求，然后按 `Enter`。`Shift+Enter` 可以换行。

例如：

- 哪些笔记提到了京都之行？
- 总结 `projects` 里我还没完成的笔记。
- 为阅读清单上的每本书新建一篇笔记。
- 把预算笔记变成带图表的画布。

点击**停止**可以中断正在生成的回答。Agent 保存修改后，Locus 会立即显示。

Agent 已经知道 Locus 的笔记、附件和画布该怎么写。如果想让它遵循你自己的规则，请把规则写进一篇笔记，并在请求中提到这篇笔记。

## 重新开始

**新建对话**会清空面板并重新开始。切换文档库或退出 Locus 时，对话也会结束。之后无法再次打开它，但记录会保留在 `~/.locus/agent-sessions` 中。

## 了解它的权限

:::caution[Agent 以你的权限执行操作]
Agent 能以你的用户权限运行 Shell 命令并修改文件，而且不会事先询问。它的操作范围不限于文档库。
:::

- [用 Git 管理文档库](organizing-notes.md#用-git-跟踪更改)，方便检查和撤销它的修改。
- 你的请求，以及 Agent 为了回答而读取的笔记，都会发送到你设置的 API。在你发出第一条消息之前，不会发送任何内容。

如果想使用你已有的 Agent，请设置 [MCP 接入](mcp.md)。
