---
title: Canvases
description: Turn a note into an interactive HTML page, reuse it as a template and export it.
group: Notes
order: 7
---

A canvas replaces a note's text with an HTML page of your own, such as a chart, a calculator or a dashboard. It runs inside Locus and needs no build step or web server.

On Windows, canvases need WebView2. On Linux, they need WebKitGTK 6.0.

:::tip[Let an Agent write it]
The [built-in Agent](built-in-agent.md) knows how canvases work. Describe the page you want and name the note it belongs to.
:::

## Create a canvas

1. Create a note named `reading-log` with an `index.md` that holds only its properties:

   ```markdown
   ---
   title: Reading log
   summary: Pages read this year.
   ---
   ```

2. In the note's folder, create `canvas/index.html`. Leave out the `<html>`, `<head>` and `<body>` tags:

   ```html
   <main class="p-6">
     <ul id="books" class="space-y-2"></ul>
     <p id="total" class="mt-4 font-bold"></p>
   </main>
   ```

3. Create `canvas/main.js`, which must export a `main` function:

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

4. Select the note. The page appears below its summary.

Tailwind CSS classes work without setup. Use `dark:` classes for the dark theme.

## See your changes

An open canvas does not reload when you save its files. Press `Command/Ctrl+R` or `F5`, or open the note again.

Leaving the note or refreshing resets the page, and a canvas cannot save files. Keep data you need in the note's folder.

## Reuse a canvas

Another note can show the same page with its own data. Instead of `index.html`, give it a `canvas/index.json`:

```json
{
  "template": "locus://reading-log",
  "data": [
    { "title": "The Left Hand of Darkness", "pages": 304 }
  ]
}
```

`template` is the address of the note that has the page, and `data` is what its `main` function receives. Opened directly, the template receives `null`, so the example above shows its sample books.

## Read files and link notes

| To | Write |
| --- | --- |
| Load a file from the `canvas` folder | `fetch('books.json')` |
| Load a file from any note | `fetch('locus://reading-log/assets/books.json')` |
| Read the text of a note | `fetch('locus://reading-list/index.md?part=body')` |
| Link to a note | `<a href="locus://reading-list">Reading list</a>` |

A canvas can load images from HTTPS addresses, and data if the server allows it. Scripts, styles and fonts must be in your library.

:::caution[Open only canvases you trust]
A canvas can read every note in the library and send data to the internet. Check canvases from other people before you open them.
:::

## Export a canvas

1. Open the note and wait for the page to load.
2. Choose **More actions → Export canvas**.

Locus saves a ZIP file in your Downloads folder, or in the [export directory](settings.md#general) you set. It holds `canvas.html` and the files the page has loaded, up to 64 MiB, but not what you entered in the page.

Browsers may block parts of a page opened from disk. If the exported page stays empty, unpack the ZIP file and run a local web server in its folder:

```sh
python3 -m http.server
```

Then open `http://localhost:8000/canvas.html`.
