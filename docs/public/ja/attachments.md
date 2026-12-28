---
title: 画像と添付ファイル
description: ノートに画像、ギャラリー、ファイルを追加します。
group: ノート
order: 6
---

ノートの画像とファイルは、`index.md` の隣にある `assets` フォルダに入れます。

```text
kyoto/
├── index.md
└── assets/
    ├── garden.jpg
    ├── temple.jpg
    └── tickets.pdf
```

## 画像を表示する

```markdown
![Moss garden in the rain](assets/garden.jpg)
```

Locus は PNG、JPEG、GIF を表示します。ファイル名の空白は `%20` と書きます。

Web 上の画像も使えます。ノートを開くと Locus が画像を読み込むため、そのサーバーにはアクセスが伝わります。

## ギャラリーを表示する

`gallery` ブロックは画像をサムネイルで表示します。サムネイルを選ぶと拡大します。

````markdown
```gallery
![Moss garden in the rain](assets/garden.jpg)
![Temple gate at dusk](assets/temple.jpg)
```
````

どの画像にも角かっこの中に説明が必要です。画像はこのノートの `assets` フォルダに入れてください。

## ファイルをリンクする

```markdown
[Train tickets](assets/tickets.pdf)
```

リンクを選ぶと、ファイルマネージャにそのファイルが表示され、そこから開けます。

古いノートには、ファイルを 1 行ずつ並べる `attachments` ブロックが残っていることがあります。今も使えますが、新しいノートでは普通のリンクで十分です。

## 画像が表示されないとき

| 確認すること | 条件 |
| --- | --- |
| 場所 | `index.md` の隣ではなく、ノートの `assets` または `canvas` フォルダにある |
| 形式 | PNG、JPEG、GIF のいずれか |
| サイズ | 32 MiB 以下、かつ 6400 万画素以下 |
| 枚数 | 読み込まれるのは 1 つのノートにつき最初の 64 枚まで |
