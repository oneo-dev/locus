---
title: はじめに
description: Locus の概要とノートの保存方法、最初に読むページを紹介します。
order: 1
---

Locus は、macOS、Windows、Linux で使える Markdown ノートブックです。ノートは、自分で選んだフォルダの中にある普通のファイルのままです。このフォルダをライブラリと呼びます。ノートを読んだり見て回ったりするのは Locus で、書くのは好きなエディタや Agent で行います。

ノートは、それぞれ `index.md` を含むフォルダです。添付ファイルと子ノートは、このファイルの隣に置きます。

```text
Notes/
├── reading-list/
│   └── index.md
└── trips/
    ├── index.md
    ├── assets/
    │   └── map.png
    └── kyoto/
        └── index.md
```

## 最初のステップ

1. [Locus をインストールします](installing.md)。
2. [ライブラリを開き、最初のノートを書きます](first-note.md)。
3. 検索、リンク、キーボードショートカットで[ノートを探して読みます](reading-notes.md)。
4. フォルダ、プロパティ、アイコン、Git で[ノートを整理します](organizing-notes.md)。

## さらに使いこなす

| したいこと | 読むページ |
| --- | --- |
| ノートに画像、ギャラリー、ファイルを表示する | [画像と添付ファイル](attachments.md) |
| ノートをインタラクティブなページにする | [キャンバス](canvases.md) |
| ノートのつながりを見る | [関係グラフ](relation-graph.md) |
| Locus 内の Agent にノートの検索や編集を頼む | [内蔵 Agent](built-in-agent.md) |
| ほかの Agent がノートを見つけられるようにする | [MCP アクセス](mcp.md) |
| テーマ、言語、エディタ、書き出しフォルダを変える | [設定](settings.md) |
| Locus を最新に保つ | [アップデート](updates.md) |

## Locus がライブラリに加える変更

Locus には独自のエディタがなく、ノートのコピーも作りません。Locus がライブラリに書き込むのは、ノートのアイコンをアップロードしたときだけです。内蔵 Agent にノートの作業を頼むと、Agent もライブラリ内のファイルを変更できます。

不具合の報告や機能の提案は [GitHub Issues](https://github.com/oneo-dev/locus/issues) へお寄せください。
