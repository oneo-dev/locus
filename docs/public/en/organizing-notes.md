---
title: Organize your notes
description: Nest notes, set their properties and icons, link them and track changes with Git.
group: Notes
order: 5
---

The folders in your library are the tree in the sidebar. You organize notes by arranging folders, in your file manager or editor.

## Nest notes

Put a note's folder inside another note to make it a child:

```text
trips/
├── index.md
├── kyoto/
│   └── index.md
└── lisbon/
    └── index.md
```

The outer folder can also do without `index.md`. Locus then shows it as a plain folder, as long as it contains notes.

Notes are sorted by folder name, not by title. Start folder names with numbers, such as `01-plan`, to choose the order.

## Set properties

Properties go between two `---` lines at the top of `index.md`:

```markdown
---
title: Kyoto
summary: Five days in April.
icon: 🌸
status: booked
---
```

| Property | Use |
| --- | --- |
| `title` | The name shown in Locus; without it, the folder name |
| `summary` | A short text above the note, also used by search |
| `icon` | An emoji shown beside the title |
| Anything else | Shown in a list above the note |

:::caution[Write valid YAML]
Put quotes around a title that is only a number or date, such as `"2026"`, or one that contains a colon followed by a space. A mistake in one note's properties stops Locus from loading the library; the message names the file to fix.
:::

## Use a picture as an icon

1. Select the note and choose **More actions → Upload icon**.
2. Select a PNG file.

Locus shrinks the picture to fit 64 × 64 pixels, saves it as `assets/icon.png` in the note and sets the `icon` property.

## Link notes

Link to another note with a path relative to the current note's folder:

```markdown
See the [packing list](../packing/index.md).
```

You can also use the note's address in the library. Select the note and choose **Copy reference** to copy it:

```markdown
See the [packing list](locus://trips/packing).
```

Links open the note itself. Locus does not support links to a heading in another note.

## Move or rename a note

Move or rename the whole folder, so its attachments and child notes go with it. Locus does not rewrite links, so update the notes that link to it.

## Track changes with Git

Make your library a Git repository to keep its history and undo mistakes:

```sh
cd path/to/library
git init
git add .
git commit -m "Start my notes"
```

A dot in the sidebar then marks notes with uncommitted changes. The library must be the top folder of the repository, and Git must be installed. After a commit, press `F5` to update the dots.

## Folders Locus skips

| Folder | Why |
| --- | --- |
| `assets` | Holds a note's [attachments](attachments.md) |
| `canvas` | Holds a note's [canvas](canvases.md) |
| `node_modules` | Holds installed packages |
| Names that start with `.` | Hidden folders |
| Symbolic links | They can lead outside the library |
