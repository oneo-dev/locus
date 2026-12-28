---
title: Settings
description: Change the library, editor, theme and language, and find where Locus keeps its files.
group: App
order: 11
---

Choose **Settings** at the bottom of the sidebar, or press `Command/Ctrl+,`. Changes apply at once, except a new MCP port, which needs **Apply connection**.

## General

| Setting | Use |
| --- | --- |
| **Library** | Choose **Select library** to open another folder |
| **Editor** | What **Edit note** opens: the system's app for Markdown files, or Visual Studio Code |
| **Export directory** | Where canvases are exported; `~/Downloads` if empty |

Visual Studio Code needs its `code` command. If **Edit note** reports an error, run **Shell Command: Install 'code' command in PATH** from the command palette of Visual Studio Code.

## Appearance

| Setting | Use |
| --- | --- |
| **Theme** | **light**, **dark**, or **system** to follow your computer |
| **Language** | English, Simplified or Traditional Chinese, Japanese or Korean |

The button at the bottom right of the sidebar also changes the theme. The language applies to Locus only and never changes your notes.

## Other pages

| Page | Read |
| --- | --- |
| **About** | [Updates](updates.md) |
| **Agent** | [Built-in Agent](built-in-agent.md#set-up-the-agent) |
| **MCP** | [MCP access](mcp.md#connect) |

## Close the window

On macOS, closing the window keeps Locus running, so MCP access stays available. Press `Command+Q` to quit. On Windows and Linux, closing the window quits Locus.

## Where Locus keeps its files

Everything except your notes is in the `.locus` folder of your home folder:

| Path | Contents |
| --- | --- |
| `~/.locus/settings.yaml` | Your settings, including the Agent's API key |
| `~/.locus/state.yaml` | The last open note, expanded folders and sidebar width |
| `~/.locus/agent-sessions` | Records of conversations with the built-in Agent |
| `~/.locus/agent-skills` | Instructions for the built-in Agent, replaced each time it starts |

Quit Locus before you edit `settings.yaml`. If the file changes while Locus is running, Locus does not save over it and asks you to restart.
