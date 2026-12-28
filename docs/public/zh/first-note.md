---
title: 写下第一篇笔记
description: 把一个文件夹作为文档库打开，用任意编辑器添加笔记，然后在 Locus 中阅读。
group: 快速开始
order: 3
---

文档库就是存放笔记的文件夹。你可以新建一个空文件夹，也可以使用已有的文件夹。

## 打开文档库

1. 打开 Locus，点击**打开文档库**。
2. 选择文件夹。

下次启动时，Locus 会打开同一个文档库。要切换到其他文档库，按 `Command/Ctrl+O`。

## 编写笔记

Locus 负责显示笔记，编写则交给你的编辑器。

1. 在文档库中新建名为 `reading-list` 的文件夹。
2. 在这个文件夹中新建 `index.md` 文件，写入以下内容：

   ```markdown
   ---
   title: Reading list
   summary: Books to read this winter.
   ---

   - [x] Invisible Cities
   - [ ] The Left Hand of Darkness
   ```

3. 保存文件。侧栏中会出现 **Reading list**，选中它即可阅读。

编辑器每次保存后，Locus 都会立即显示改动。

:::note[只有包含 index.md 的文件夹才是笔记]
Locus 不会列出 `ideas.md` 这样的单独文件。要把它变成笔记，请将它移到自己的文件夹中并改名：`ideas/index.md`。
:::

## 编辑笔记

选中笔记，然后使用右上角的按钮：

- **编辑笔记**：在编辑器中打开 `index.md`。
- **打开所在目录**：打开笔记所在的文件夹，你可以在里面添加附件和子笔记。

Locus 使用系统中打开 Markdown 文件的默认应用。要改用 Visual Studio Code，请[更改编辑器](settings.md#通用)。

## 下一步

- [查找和阅读笔记](reading-notes.md)
- [整理笔记](organizing-notes.md)
- [让内置 Agent 替你写笔记](built-in-agent.md)
