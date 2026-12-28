---
title: キャンバス
description: ノートをインタラクティブな HTML ページにし、テンプレートとして再利用し、書き出します。
group: ノート
order: 7
---

キャンバスは、ノートの本文の代わりに、グラフ、計算ツール、ダッシュボードなど自作の HTML ページを表示します。Locus の中で動き、ビルドも Web サーバーも必要ありません。

キャンバスには、Windows では WebView2、Linux では WebKitGTK 6.0 が必要です。

:::tip[Agent に書いてもらう]
[内蔵 Agent](built-in-agent.md) はキャンバスの仕組みを知っています。作りたいページと、それを置くノートを伝えてください。
:::

## キャンバスを作る

1. `reading-log` という名前のノートを作り、`index.md` にはプロパティだけを書きます。

   ```markdown
   ---
   title: Reading log
   summary: Pages read this year.
   ---
   ```

2. ノートのフォルダに `canvas/index.html` を作ります。`<html>`、`<head>`、`<body>` タグは書きません。

   ```html
   <main class="p-6">
     <ul id="books" class="space-y-2"></ul>
     <p id="total" class="mt-4 font-bold"></p>
   </main>
   ```

3. `canvas/main.js` を作ります。`main` 関数を必ずエクスポートします。

   ```js
   export async function main(data) {
     const books = data ?? [
       { title: 'Invisible Cities', pages: 165 },
       { title: 'Walden', pages: 352 },
     ];
     const list = document.getElementById('books');
     for (const book of books) {
       const item = document.createElement('li');
       item.textContent = `${book.title}: ${book.pages}`;
       list.append(item);
     }
     const total = books.reduce((sum, book) => sum + book.pages, 0);
     document.getElementById('total').textContent = total;
   }
   ```

4. ノートを選びます。概要の下にページが表示されます。

Tailwind CSS のクラスは設定なしで使えます。ダークテーマには `dark:` クラスを使います。

## 変更を確認する

開いているキャンバスは、ファイルを保存しても自動では読み込み直されません。`Command/Ctrl+R` か `F5` を押すか、ノートを開き直します。

ノートを離れたり再読み込みしたりすると、ページは最初の状態に戻ります。キャンバスはファイルを保存できないため、残したいデータはノートのフォルダに置いてください。

## キャンバスを再利用する

別のノートで、同じページを違うデータで表示できます。そのノートには `index.html` の代わりに `canvas/index.json` を作ります。

```json
{
  "template": "locus://reading-log",
  "data": [
    { "title": "The Left Hand of Darkness", "pages": 304 }
  ]
}
```

`template` はページを持つノートのアドレス、`data` はその `main` 関数に渡される内容です。テンプレートを直接開くと `null` が渡されるので、上の例では見本の本が表示されます。

## ファイルを読み、ノートへリンクする

| したいこと | 書き方 |
| --- | --- |
| `canvas` フォルダのファイルを読み込む | `fetch('books.json')` |
| 任意のノートのファイルを読み込む | `fetch('locus://reading-log/assets/books.json')` |
| ノートの本文を読む | `fetch('locus://reading-list/index.md?part=body')` |
| ノートへリンクする | `<a href="locus://reading-list">Reading list</a>` |

キャンバスは HTTPS のアドレスから画像を読み込めます。サーバーが許可していれば、データも読み込めます。スクリプト、スタイル、フォントはライブラリに置く必要があります。

:::caution[信頼できるキャンバスだけを開いてください]
キャンバスはライブラリのすべてのノートを読み取り、データをインターネットに送信できます。ほかの人が作ったキャンバスは、開く前に中身を確認してください。
:::

## キャンバスを書き出す

1. ノートを開き、ページの読み込みが終わるまで待ちます。
2. **その他の操作 → キャンバスを書き出す**を選びます。

Locus は ZIP ファイルを「ダウンロード」フォルダか、設定した[書き出しフォルダ](settings.md#一般)に保存します。ZIP には `canvas.html` と、ページが読み込んだファイルが合計 64 MiB まで入ります。ページに入力した内容は含まれません。

ディスクから開いたページの一部をブラウザが止めることがあります。書き出したページに何も表示されないときは、ZIP ファイルを展開し、そのフォルダでローカル Web サーバーを起動します。

```sh
python3 -m http.server
```

その後、`http://localhost:8000/canvas.html` を開きます。
