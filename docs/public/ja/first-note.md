---
title: 最初のノートを書く
description: フォルダをライブラリとして開き、好きなエディタでノートを追加して、Locus で読みます。
group: 導入
order: 3
---

ライブラリは、ノートを入れるフォルダです。空のフォルダを新しく作っても、すでにあるフォルダを使ってもかまいません。

## ライブラリを開く

1. Locus を開き、**ライブラリを開く**をクリックします。
2. フォルダを選びます。

次回からは同じライブラリが開きます。別のライブラリに切り替えるには、`Command/Ctrl+O` を押します。

## ノートを書く

Locus はノートを表示するアプリです。書くのはエディタで行います。

1. ライブラリに `reading-list` という名前のフォルダを作ります。
2. そのフォルダに `index.md` というファイルを作り、次の内容を書きます。

   ```markdown
   ---
   title: Reading list
   summary: Books to read this winter.
   ---

   - [x] Invisible Cities
   - [ ] The Left Hand of Darkness
   ```

3. ファイルを保存します。サイドバーに **Reading list** が現れるので、選んで読みます。

エディタで保存した変更は、すぐに Locus に表示されます。

:::note[ノートになるのは index.md を含むフォルダだけです]
`ideas.md` のような単独のファイルは Locus に表示されません。ノートにするには、専用のフォルダに移して `ideas/index.md` に名前を変えます。
:::

## ノートを編集する

ノートを選び、右上のボタンを使います。

- **ノートを編集**は、エディタで `index.md` を開きます。
- **フォルダを開く**は、ノートのフォルダを開きます。添付ファイルや子ノートはここに追加します。

Locus は、システムで Markdown ファイルに関連付けられたアプリを使います。Visual Studio Code を使うには、[エディタを変更します](settings.md#一般)。

## 次のステップ

- [ノートを探して読む](reading-notes.md)
- [ノートを整理する](organizing-notes.md)
- [内蔵 Agent にノートを書いてもらう](built-in-agent.md)
