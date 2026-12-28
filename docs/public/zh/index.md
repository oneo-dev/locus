---
title: 简介
description: Locus 是什么、如何保存笔记，以及从哪里开始。
order: 1
---

Locus 是一款 Markdown 笔记本，支持 macOS、Windows 和 Linux。笔记始终是普通文件，放在你选择的文件夹里，这个文件夹称为文档库。你在 Locus 中阅读和浏览笔记，用任意编辑器或 Agent 来编写。

每篇笔记都是一个包含 `index.md` 的文件夹，附件和子笔记就放在这个文件旁边：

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

## 从这里开始

1. 在电脑上[安装 Locus](installing.md)。
2. [打开文档库并写下第一篇笔记](first-note.md)。
3. 通过搜索、链接和快捷键[查找和阅读笔记](reading-notes.md)。
4. 用文件夹、属性、图标和 Git [整理笔记](organizing-notes.md)。

## 更进一步

| 想要 | 阅读 |
| --- | --- |
| 在笔记中展示图片、图库和文件 | [图片与附件](attachments.md) |
| 把笔记变成可交互的页面 | [画布](canvases.md) |
| 查看笔记之间的联系 | [关系图谱](relation-graph.md) |
| 让 Locus 里的 Agent 查找或编辑笔记 | [内置 Agent](built-in-agent.md) |
| 让其他 Agent 找到你的笔记 | [MCP 接入](mcp.md) |
| 更改主题、语言、编辑器或导出目录 | [设置](settings.md) |
| 让 Locus 保持最新 | [更新](updates.md) |

## Locus 会改动文档库里的什么

Locus 没有自己的编辑器，也不会另存一份笔记。只有在你上传笔记图标时，它才会写入文档库。当你让内置 Agent 处理笔记时，它也可以修改其中的文件。

欢迎在 [GitHub Issues](https://github.com/oneo-dev/locus/issues) 报告问题或提出功能建议。
