---
title: Write your first note
description: Open a folder as your library, add a note with any editor and read it in Locus.
group: Get started
order: 3
---

A library is a folder that holds your notes. Create an empty folder for it, or use one you already have.

## Open a library

1. Open Locus and choose **Open library**.
2. Select the folder.

Locus opens the same library next time. To switch to another one, press `Command/Ctrl+O`.

## Write a note

Locus shows notes and leaves writing to your editor.

1. In your library, create a folder named `reading-list`.
2. In that folder, create a file named `index.md` with this text:

   ```markdown
   ---
   title: Reading list
   summary: Books to read this winter.
   ---

   - [x] Invisible Cities
   - [ ] The Left Hand of Darkness
   ```

3. Save the file. **Reading list** appears in the sidebar; select it to read it.

Locus shows each change as soon as your editor saves it.

:::note[Only folders with index.md are notes]
Locus does not list a loose file such as `ideas.md`. To bring it in, move it to a folder of its own and rename it: `ideas/index.md`.
:::

## Edit a note

Select the note, then use the buttons at the top right:

- **Edit note** opens `index.md` in your editor.
- **Open directory** opens the note's folder, where you can add attachments and child notes.

Locus uses the app your system opens Markdown files with. To use Visual Studio Code instead, [change the editor](settings.md#general).

## Next step

- [Find and read notes](reading-notes.md)
- [Organize your notes](organizing-notes.md)
- [Let the built-in Agent write notes for you](built-in-agent.md)
