---
title: 设置
description: 更改文档库、编辑器、主题和语言，并了解 Locus 的文件存放在哪里。
group: 应用
order: 11
---

点击侧栏底部的**设置**，或按 `Command/Ctrl+,`。更改会立即生效；只有 MCP 端口需要点击**应用连接设置**。

## 通用

| 设置 | 用途 |
| --- | --- |
| **文档库** | 点击**选择文档库**，打开其他文件夹 |
| **编辑器** | **编辑笔记**使用的应用：系统中打开 Markdown 文件的应用，或 Visual Studio Code |
| **导出目录** | 画布的导出位置；留空则为 `~/Downloads` |

使用 Visual Studio Code 需要它的 `code` 命令。如果**编辑笔记**报错，请在 Visual Studio Code 的命令面板中运行 **Shell Command: Install 'code' command in PATH**。

## 外观

| 设置 | 用途 |
| --- | --- |
| **主题** | **浅色**、**深色**，或与电脑保持一致的**跟随系统** |
| **语言** | 英语、简体中文、繁体中文、日语或韩语 |

侧栏右下角的按钮也可以切换主题。语言只影响 Locus 的界面，不会改变你的笔记。

## 其他页面

| 页面 | 阅读 |
| --- | --- |
| **关于** | [更新](updates.md) |
| **Agent** | [内置 Agent](built-in-agent.md#设置-agent) |
| **MCP** | [MCP 接入](mcp.md#连接) |

## 关闭窗口

在 macOS 上，关闭窗口后 Locus 仍会运行，MCP 接入也保持可用。按 `Command+Q` 退出。在 Windows 和 Linux 上，关闭窗口就会退出 Locus。

## Locus 的文件存放在哪里

除笔记以外，所有内容都在用户主目录的 `.locus` 文件夹中：

| 路径 | 内容 |
| --- | --- |
| `~/.locus/settings.yaml` | 你的设置，包括 Agent 的 API 密钥 |
| `~/.locus/state.yaml` | 上次打开的笔记、展开的文件夹和侧栏宽度 |
| `~/.locus/agent-sessions` | 与内置 Agent 的对话记录 |
| `~/.locus/agent-skills` | 内置 Agent 使用的说明，每次启动时都会替换 |

编辑 `settings.yaml` 之前请先退出 Locus。如果文件在 Locus 运行期间被修改，Locus 不会覆盖它，而是提示你重新启动。
