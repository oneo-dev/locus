# Old website

`website/` holds only static pages that send the old GitHub Pages addresses to the [new website](https://apps.oneo.me/locus/). There is nothing to build.

Each old language address has its own page, and `404.html` sends every other address to the English home page.

[deploy-pages.yml](../.github/workflows/deploy-pages.yml) publishes the folder as it is, on pushes to `main` that change it or by hand. GitHub Pages must use "GitHub Actions" as its source.
