---
title: Find and read notes
description: Search for notes, follow links, and see which Markdown and shortcuts Locus supports.
group: Notes
order: 4
---

Select a note in the sidebar to read it. To jump straight to one, press `Command/Ctrl+F`.

## Search for a note

**Search notes** matches titles, summaries and folder names. It also runs commands such as **Relation graph** and **Settings**.

Search does not look inside notes. To find text in them, ask the [built-in Agent](built-in-agent.md) or search the library in your editor.

## Follow links

- A link to a note opens it in Locus.
- A link to an attachment shows the file in your file manager.
- A web or mail address opens in your default app.

**Back** and **Forward** return to notes you visited, as do the side buttons of a mouse.

## Use Markdown

Locus reads standard Markdown and these additions:

| Addition | Write |
| --- | --- |
| Tables, task lists and strikethrough | As on GitHub |
| Footnotes | `[^1]` in the text, then `[^1]: The note.` |
| Alerts | A quote that starts with `[!NOTE]`, `[!TIP]` or `[!WARNING]` |
| Formulas | `$E = mc^2$`, or `$$` on the lines before and after |
| Image galleries | A [`gallery` block](attachments.md#show-a-gallery) |

You can select text anywhere in a note and copy it.

## Refresh

Locus follows file changes by itself. If a note looks out of date, for example on a network drive, press `F5` to read the library again.

## Keyboard shortcuts

| Shortcut | Action |
| --- | --- |
| `Command/Ctrl+F` | Search notes and commands |
| `Command/Ctrl+[` or `Alt+Left` | Back |
| `Command/Ctrl+]` or `Alt+Right` | Forward |
| `Command/Ctrl+Shift+A` | Show or hide the built-in Agent |
| `Command/Ctrl+O` | Open another library |
| `Command/Ctrl+R` or `F5` | Refresh |
| `Command/Ctrl+,` | Settings |
