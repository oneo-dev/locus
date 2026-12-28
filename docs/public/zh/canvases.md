---
title: 画布
description: 把笔记变成可交互的 HTML 页面，作为模板复用，并导出。
group: 笔记
order: 7
---

画布用你自己的 HTML 页面代替笔记正文，例如图表、计算器或仪表盘。它直接在 Locus 中运行，不需要构建，也不需要 Web 服务器。

在 Windows 上，画布需要 WebView2；在 Linux 上，需要 WebKitGTK 6.0。

:::tip[让 Agent 来写]
[内置 Agent](built-in-agent.md) 了解画布的工作方式。描述你想要的页面，并告诉它放在哪篇笔记中。
:::

## 创建画布

1. 新建名为 `reading-log` 的笔记，`index.md` 中只写属性：

   ```markdown
   ---
   title: Reading log
   summary: Pages read this year.
   ---
   ```

2. 在笔记的文件夹中新建 `canvas/index.html`。不要写 `<html>`、`<head>` 和 `<body>` 标签：

   ```html
   <main class="p-6">
     <ul id="books" class="space-y-2"></ul>
     <p id="total" class="mt-4 font-bold"></p>
   </main>
   ```

3. 新建 `canvas/main.js`，它必须导出 `main` 函数：

   ```js
   export async function main(data) {
     const books = data ?? [
       { title: 'Invisible Cities', pages: 165 },
       { title: 'Walden', pages: 352 },
     ];
     const list = document.getElementById('books');
     for (const book of books) {
       const item = document.createElement('li');
       item.textContent = `${book.title}: ${book.pages}`;
       list.append(item);
     }
     const total = books.reduce((sum, book) => sum + book.pages, 0);
     document.getElementById('total').textContent = total;
   }
   ```

4. 选中这篇笔记，页面会显示在摘要下方。

Tailwind CSS 的类无需配置即可使用。深色主题请使用 `dark:` 类。

## 查看修改效果

保存文件后，已打开的画布不会自动重新加载。请按 `Command/Ctrl+R` 或 `F5`，或重新打开笔记。

离开笔记或刷新都会重置页面，而且画布无法保存文件。需要保留的数据请放在笔记的文件夹中。

## 复用画布

另一篇笔记可以用自己的数据显示同一个页面。为它创建 `canvas/index.json`，代替 `index.html`：

```json
{
  "template": "locus://reading-log",
  "data": [
    { "title": "The Left Hand of Darkness", "pages": 304 }
  ]
}
```

`template` 是包含页面的笔记的地址，`data` 是传给 `main` 函数的内容。直接打开模板时，它收到的是 `null`，所以上面的示例会显示自带的书目。

## 读取文件和链接笔记

| 想要 | 写法 |
| --- | --- |
| 加载 `canvas` 文件夹中的文件 | `fetch('books.json')` |
| 加载任意笔记中的文件 | `fetch('locus://reading-log/assets/books.json')` |
| 读取笔记的正文 | `fetch('locus://reading-list/index.md?part=body')` |
| 链接到笔记 | `<a href="locus://reading-list">Reading list</a>` |

画布可以从 HTTPS 地址加载图片，在服务器允许时也可以加载数据。脚本、样式和字体必须放在文档库中。

:::caution[只打开你信任的画布]
画布可以读取文档库中的所有笔记，也可以向互联网发送数据。打开别人制作的画布之前，请先检查内容。
:::

## 导出画布

1. 打开笔记，等待页面加载完成。
2. 选择**更多操作 → 导出画布**。

Locus 会把 ZIP 文件保存到“下载”文件夹，或你设置的[导出目录](settings.md#通用)。其中包含 `canvas.html` 和页面已加载的文件，总计不超过 64 MiB，但不包含你在页面中输入的内容。

浏览器可能会阻止从磁盘打开的页面运行部分功能。如果导出的页面是空白的，请解压 ZIP 文件，并在解压后的文件夹中运行本地 Web 服务器：

```sh
python3 -m http.server
```

然后打开 `http://localhost:8000/canvas.html`。
