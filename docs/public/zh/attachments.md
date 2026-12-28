---
title: 图片与附件
description: 在笔记中添加图片、图库和文件。
group: 笔记
order: 6
---

把笔记的图片和文件放在 `index.md` 旁边的 `assets` 文件夹中：

```text
kyoto/
├── index.md
└── assets/
    ├── garden.jpg
    ├── temple.jpg
    └── tickets.pdf
```

## 显示图片

```markdown
![Moss garden in the rain](assets/garden.jpg)
```

Locus 支持 PNG、JPEG 和 GIF 文件。文件名中的空格请写成 `%20`。

网络图片也可以显示。打开笔记时 Locus 会加载它们，因此图片所在的服务器能看到这次请求。

## 显示图库

`gallery` 代码块会把图片显示为缩略图，点击即可放大：

````markdown
```gallery
![Moss garden in the rain](assets/garden.jpg)
![Temple gate at dusk](assets/temple.jpg)
```
````

每张图片都要在方括号中写明描述，并且必须位于这篇笔记的 `assets` 文件夹中。

## 链接文件

```markdown
[Train tickets](assets/tickets.pdf)
```

点击链接会在文件管理器中显示该文件，你可以从那里打开它。

旧笔记中可能有 `attachments` 代码块，它会逐行列出文件。这种写法仍然有效，但新笔记使用普通链接即可。

## 图片没有显示时

| 检查 | 限制 |
| --- | --- |
| 位置 | 文件在某篇笔记的 `assets` 或 `canvas` 文件夹中，而不是直接放在 `index.md` 旁边 |
| 格式 | PNG、JPEG 或 GIF |
| 大小 | 不超过 32 MiB 和 6400 万像素 |
| 数量 | Locus 只加载每篇笔记的前 64 张图片 |
