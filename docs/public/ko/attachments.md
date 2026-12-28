---
title: 이미지와 첨부 파일
description: 노트에 이미지, 갤러리, 파일을 추가합니다.
group: 노트
order: 6
---

노트의 이미지와 파일은 `index.md` 옆의 `assets` 폴더에 둡니다.

```text
kyoto/
├── index.md
└── assets/
    ├── garden.jpg
    ├── temple.jpg
    └── tickets.pdf
```

## 이미지 표시하기

```markdown
![Moss garden in the rain](assets/garden.jpg)
```

Locus는 PNG, JPEG, GIF 파일을 표시합니다. 파일 이름의 공백은 `%20`으로 씁니다.

웹에 있는 이미지도 쓸 수 있습니다. 노트를 열 때 Locus가 이미지를 불러오므로 해당 서버에 요청이 전달됩니다.

## 갤러리 표시하기

`gallery` 블록은 이미지를 축소판으로 보여 줍니다. 하나를 선택하면 크게 볼 수 있습니다.

````markdown
```gallery
![Moss garden in the rain](assets/garden.jpg)
![Temple gate at dusk](assets/temple.jpg)
```
````

모든 이미지는 대괄호 안에 설명이 있어야 하고, 이 노트의 `assets` 폴더에 있어야 합니다.

## 파일 링크하기

```markdown
[Train tickets](assets/tickets.pdf)
```

링크를 선택하면 파일 관리자에서 해당 파일을 보여 주며, 거기서 열 수 있습니다.

오래된 노트에는 파일을 한 줄씩 나열하는 `attachments` 블록이 있을 수 있습니다. 지금도 동작하지만 새 노트에는 일반 링크면 충분합니다.

## 이미지가 나타나지 않을 때

| 확인할 것 | 조건 |
| --- | --- |
| 위치 | 파일이 `index.md` 바로 옆이 아니라 노트의 `assets` 또는 `canvas` 폴더에 있음 |
| 형식 | PNG, JPEG 또는 GIF |
| 크기 | 32 MiB 이하이면서 6400만 픽셀 이하 |
| 개수 | 노트마다 처음 64개 이미지만 불러옴 |
