---
title: MCP access
description: Let another Agent on your computer find your notes through a local MCP server.
group: Agents
order: 10
---

Locus can run a local MCP server that helps another Agent find your notes. The Agent then reads and edits the files with its own tools, so it must run on the same computer.

The [built-in Agent](built-in-agent.md) does not need this server.

## Connect

1. Open a library in Locus.
2. Turn on **Settings → MCP → Enable read-only discovery**.
3. Add this Streamable HTTP address to your Agent:

   ```text
   http://127.0.0.1:2301/mcp
   ```

Keep Locus running while your Agent uses the server.

To use another port, change **Port** and choose **Apply connection**. **Status** shows the current address, or the reason the server could not start.

## Tools

| Tool | Use |
| --- | --- |
| `list_articles` | Browse the notes in a folder |
| `search_articles` | Find notes by path, title, summary or body text |
| `resolve_article` | Turn a note path or `locus://` address into file paths |

The server never changes notes, and only programs on this computer can connect. It always serves the library open in Locus.

## Teach your Agent the note format

Locus does not install anything into other Agents. To have yours follow the note, attachment and canvas conventions, give it the [Locus skill](../../../source/resources/skills/locus/SKILL.md).
