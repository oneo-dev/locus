---
title: 查找和阅读笔记
description: 搜索笔记、打开链接，并了解 Locus 支持的 Markdown 语法和快捷键。
group: 笔记
order: 4
---

在侧栏中选中一篇笔记即可阅读。要直接跳转到某篇笔记，按 `Command/Ctrl+F`。

## 搜索笔记

**搜索笔记**会匹配标题、摘要和文件夹名称，也可以执行**关系图谱**、**设置**等命令。

它不会搜索正文。要查找正文内容，可以询问[内置 Agent](built-in-agent.md)，或在编辑器中搜索文档库。

## 打开链接

- 指向笔记的链接会在 Locus 中打开。
- 指向附件的链接会在文件管理器中显示该文件。
- 网址和邮件地址会用默认应用打开。

**返回**和**前进**可以回到看过的笔记，鼠标侧键也有同样的作用。

## 使用 Markdown

Locus 支持标准 Markdown，以及以下扩展：

| 扩展 | 写法 |
| --- | --- |
| 表格、任务列表和删除线 | 与 GitHub 相同 |
| 脚注 | 正文中写 `[^1]`，再写 `[^1]: The note.` |
| 提示框 | 以 `[!NOTE]`、`[!TIP]` 或 `[!WARNING]` 开头的引用 |
| 公式 | `$E = mc^2$`，或在公式前后各用一行 `$$` |
| 图库 | [`gallery` 代码块](attachments.md#显示图库) |

笔记中的文字都可以选中并复制。

## 刷新

Locus 会自动跟随文件变化。如果笔记看起来不是最新的，例如放在网络磁盘上时，按 `F5` 重新读取文档库。

## 键盘快捷键

| 快捷键 | 操作 |
| --- | --- |
| `Command/Ctrl+F` | 搜索笔记和命令 |
| `Command/Ctrl+[` 或 `Alt+Left` | 返回 |
| `Command/Ctrl+]` 或 `Alt+Right` | 前进 |
| `Command/Ctrl+Shift+A` | 显示或隐藏内置 Agent |
| `Command/Ctrl+O` | 打开其他文档库 |
| `Command/Ctrl+R` 或 `F5` | 刷新 |
| `Command/Ctrl+,` | 设置 |
