---
title: Built-in Agent
description: Connect an AI model and ask it to find, explain and edit your notes.
group: Agents
order: 9
---

The built-in Agent works on the open library in a panel beside your notes. It uses an AI model you provide, through any API compatible with OpenAI's Chat Completions.

## Set up the Agent

1. Open **Settings → Agent**.
2. Enter the **API key** and **Model** from your provider.
3. If your provider is not OpenAI, enter its **API URL**. The default is `https://api.openai.com/v1`.

Choose a model that can use tools, because the Agent needs them to read your notes. For a local server that needs no key, enter any text as the key.

:::caution[The key is stored as plain text]
Locus keeps your API key in `~/.locus/settings.yaml`. Do not share that file.
:::

## Ask about your notes

1. Press `Command/Ctrl+Shift+A`, or choose **Agent** at the top right.
2. Type a request and press `Enter`. `Shift+Enter` starts a new line.

For example:

- Which notes mention the trip to Kyoto?
- Summarize the notes in `projects` that I have not finished.
- Create a note for each book on my reading list.
- Turn the budget note into a canvas with a chart.

Choose **Stop** to end a running answer. Edits appear in Locus as soon as the Agent saves them.

The Agent already knows how Locus notes, attachments and canvases are written. To have it follow your own rules, put them in a note and mention that note in your request.

## Start over

**New conversation** clears the panel and starts again. A conversation also ends when you switch libraries or quit Locus. You cannot reopen it later, but its records stay in `~/.locus/agent-sessions`.

## Know what it can do

:::caution[The Agent acts with your permissions]
The Agent can run shell commands and change files with your user account's permissions, and it does not ask first. Nothing limits it to your library.
:::

- [Keep your library in Git](organizing-notes.md#track-changes-with-git), so you can review and undo its edits.
- Your requests, and the notes the Agent reads to answer them, go to the API you set. Nothing is sent before your first message.

To use an Agent you already have instead, set up [MCP access](mcp.md).
