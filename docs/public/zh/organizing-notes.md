---
title: 整理笔记
description: 嵌套笔记、设置属性和图标、互相链接，并用 Git 跟踪更改。
group: 笔记
order: 5
---

文档库中的文件夹就是侧栏中的树。在文件管理器或编辑器中调整文件夹，就是在整理笔记。

## 嵌套笔记

把一篇笔记的文件夹放进另一篇笔记，它就成为子笔记：

```text
trips/
├── index.md
├── kyoto/
│   └── index.md
└── lisbon/
    └── index.md
```

外层文件夹也可以没有 `index.md`。只要里面有笔记，Locus 就会把它显示为普通文件夹。

笔记按文件夹名称排序，而不是按标题。要自定顺序，可以在文件夹名称前加上数字，例如 `01-plan`。

## 设置属性

属性写在 `index.md` 开头的两行 `---` 之间：

```markdown
---
title: Kyoto
summary: Five days in April.
icon: 🌸
status: booked
---
```

| 属性 | 用途 |
| --- | --- |
| `title` | 在 Locus 中显示的名称；不填则使用文件夹名称 |
| `summary` | 显示在正文上方的简短说明，也可被搜索到 |
| `icon` | 显示在标题旁的 Emoji |
| 其他属性 | 以列表形式显示在正文上方 |

:::caution[请写有效的 YAML]
如果标题只有数字或日期，例如 `"2026"`，或者标题中有冒号加空格，请加上引号。只要有一篇笔记的属性写错，Locus 就无法加载整个文档库；错误信息会指出需要修正的文件。
:::

## 用图片作为图标

1. 选中笔记，然后选择**更多操作 → 上传图标**。
2. 选择一个 PNG 文件。

Locus 会把图片缩小到 64 × 64 像素以内，保存为笔记中的 `assets/icon.png`，并设置 `icon` 属性。

## 链接笔记

使用相对于当前笔记文件夹的路径链接到另一篇笔记：

```markdown
See the [packing list](../packing/index.md).
```

也可以使用笔记在文档库中的地址。选中笔记，点击**复制引用**即可复制：

```markdown
See the [packing list](locus://trips/packing).
```

链接会打开整篇笔记。Locus 不支持链接到另一篇笔记中的某个标题。

## 移动或重命名笔记

请移动或重命名整个文件夹，这样附件和子笔记会一起移动。Locus 不会改写链接，请自行更新指向它的笔记。

## 用 Git 跟踪更改

把文档库变成 Git 仓库，就能保留历史记录并撤销错误的修改：

```sh
cd path/to/library
git init
git add .
git commit -m "Start my notes"
```

之后，侧栏会用圆点标出有未提交更改的笔记。文档库必须是仓库的顶层文件夹，并且电脑上需要安装 Git。提交之后，按 `F5` 更新圆点。

## Locus 会跳过的文件夹

| 文件夹 | 原因 |
| --- | --- |
| `assets` | 存放笔记的[附件](attachments.md) |
| `canvas` | 存放笔记的[画布](canvases.md) |
| `node_modules` | 存放安装的软件包 |
| 名称以 `.` 开头 | 隐藏文件夹 |
| 符号链接 | 可能指向文档库之外 |
