---
title: Images and attachments
description: Add images, galleries and files to a note.
group: Notes
order: 6
---

Keep a note's images and files in an `assets` folder beside its `index.md`:

```text
kyoto/
├── index.md
└── assets/
    ├── garden.jpg
    ├── temple.jpg
    └── tickets.pdf
```

## Show an image

```markdown
![Moss garden in the rain](assets/garden.jpg)
```

Locus shows PNG, JPEG and GIF files. In file names, write a space as `%20`.

Images on the web also work. Locus loads them when you open the note, so their server can see the request.

## Show a gallery

A `gallery` block shows images as thumbnails. Select one to enlarge it:

````markdown
```gallery
![Moss garden in the rain](assets/garden.jpg)
![Temple gate at dusk](assets/temple.jpg)
```
````

Every image needs a description in the square brackets and must be in this note's `assets` folder.

## Link a file

```markdown
[Train tickets](assets/tickets.pdf)
```

Selecting the link shows the file in your file manager, where you can open it.

Older notes may contain an `attachments` block, which lists files in rows. It still works, but ordinary links are enough for new notes.

## When an image does not appear

| Check | Limit |
| --- | --- |
| Location | The file is in the `assets` or `canvas` folder of a note, not beside `index.md` |
| Format | PNG, JPEG or GIF |
| Size | At most 32 MiB and 64 million pixels |
| Number | Locus loads the first 64 images of a note |
