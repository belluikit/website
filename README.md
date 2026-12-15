# bellui.com

The website and documentation for [Bellui](https://github.com/belluikit/bellui),
built with [Hugo](https://gohugo.io) and the [Hextra](https://github.com/imfing/hextra)
theme.

## Working on it

You need Hugo 0.146 or later (the standard edition is enough) and Go.

```sh
hugo server            # http://localhost:1313, rebuilds on save
scripts/check-examples.sh   # compile every code example against the pinned bellui
hugo --minify          # production build into public/
```

The theme is vendored in `_vendor/`, so a build needs no network access. To
move to a newer Hextra, run `hugo mod get github.com/imfing/hextra@<version>`
and then `hugo mod vendor`, and commit both.

## Code examples are compiled

Every Go snippet on the site lives in `examples/` as a real file, and pages
include it with the `example` shortcode:

```
{{< example "hello/main.go" >}}                      the whole file
{{< example file="layout/main.go" region="grid" >}}  only one region
```

A region is the lines between `//docs:start grid` and `//docs:end grid`; the
marker lines are never shown. `scripts/check-examples.sh` builds and vets the
`examples/` module against the bellui version pinned in `examples/go.mod`, and
fails if a page names a missing file or an example is shown nowhere. Do not
paste Go code into a page by hand: it will stop compiling and nobody will
notice. Shell commands and other languages are fine inline.

## Versions come from the pins

Install commands and links into the bellui source do not name a version. They
use the `version` shortcode, which reads it from `examples/go.mod` and
`examples/extensions/go.mod` when the site is built:

```
go get github.com/belluikit/bellui@{{% version %}}
go get github.com/belluikit/bellui/x/dag@{{% version "bellui/x/dag" %}}
```

So the site always names the version its examples compile against. The build
fails if the two files pin different versions of the toolkit.

When bellui is released, bump both modules and rerun the check:

```sh
v=<version>
(cd examples && go get github.com/belluikit/bellui@$v && go mod tidy)
(cd examples/extensions && go get github.com/belluikit/bellui@$v \
  github.com/belluikit/bellui/x/charts@$v github.com/belluikit/bellui/x/dag@$v \
  github.com/belluikit/bellui/x/editor@$v github.com/belluikit/bellui/x/mmedia@$v \
  github.com/belluikit/bellui/x/tables@$v && go mod tidy)
scripts/check-examples.sh
```

Then read the changelog for what the pages say about behaviour. Write a version
by hand only for a fact that belongs to that version ("Before v1.16.0, …"), so
that a bump does not change it.

How pages are written is in [WRITING.md](WRITING.md).

## Screenshots

`static/images/gallery/<page>-light.png` and `-dark.png` are captures of the
[gallery](https://github.com/belluikit/gallery) app, rendered by Bellui itself
through `Canvas.Capture()` at `BELLUI_SCALE=2`; `static/images/hello-*.png`
are the same for the hello example. Show them with the `screenshot`
shortcode, which picks the light or dark image to match the reader's theme:

```
{{< screenshot name="charts" alt="What the image shows" >}}
```

Two ways to make them:

- **The gallery app.** Run the gallery with a capture hook that switches pages
  and theme variants and writes `Canvas().Capture()` to PNG.
  `scripts/screenshots/capture.go.txt` is the hook used for the current set.
- **Any example.** `scripts/screenshots/shoot.sh <dir> <name> [WxH] [delay]`
  runs `examples/<dir>` with its `bellui.ShowAndRun` call replaced by one that
  captures both variants into `static/images/gallery/<name>-*.png` and quits.
  Programs written only to be captured live in a `shots/` directory, for
  example `examples/extensions/shots/dag/`; the check script compiles them
  but does not require a page to show their code.

The captures are at twice the window's size in points. `BELLUI_SCALE=2` does
that on a display at 1x. A Retina display already doubles, so there set
`BELLUI_SCALE=1` for the gallery hook, and run `shoot.sh` with `SHOT_SCALE=1`;
otherwise the images come out at four times the size. A window larger than
the display is shrunk to fit it, so capture on a display with room for the
largest window (1167x682 points, and 860 points tall for Charts).

Each variant is captured by its own run of the app, started with
`BELLUI_THEME=light` or `BELLUI_THEME=dark`, rather than by switching the
variant in a running app. Before v1.3.0, x/charts charts kept the colours
they were first drawn in when the variant changed (belluikit/bellui#1381).
v1.3.0 fixed that, and a run per variant still keeps the two captures
independent.

Before committing, compress new captures with
`pngquant --force --ext .png --skip-if-larger <files>`, as the rest of the
set is. It shrinks them with no visible change.

## Deploying (Cloudflare Pages)

The site is built and served by Cloudflare Pages from this repository.

| Setting | Value |
| --- | --- |
| Framework preset | Hugo |
| Build command | `hugo --minify` |
| Build output directory | `public` |
| Environment variable | `HUGO_VERSION` = `0.168.0` |

The custom domain is `bellui.com`. `bellui.io` is meant to redirect to it once DNS is set up.

Cloudflare's Email Obfuscation is on for the zone. It treats a versioned module path like `bellui@v1.3.0` as an email address. Pages that are read without JavaScript then show "[email protected]" instead (#25).

A Configuration Rule, `Docs: no email obfuscation`, turns it off for `/` and for paths under `/docs/`, `/develop/`, `/extensions/`, `/gallery/`, `/tools/`, `/libraries/` and `/about/`. It stays on for `/privacy/` and `/support/`, which show a real address.

**A new top-level section needs adding to that rule.** To check, run `curl -s https://bellui.com/<page>/ | grep -c __cf_email__`. It gives 0 on a page the rule covers.

## Live demo

`/demo/` runs the [gallery](https://github.com/belluikit/gallery) in the
browser. The page and its small files are in `static/demo/`, generated by
`bellui package -os web --release` in a gallery checkout. The `.wasm` is too
large for Cloudflare Pages (25 MiB per file), so it lives in the
`bellui-assets` R2 bucket, served at `https://assets.bellui.com/`.

To update it:

1. Build the gallery: `bellui package -os web --release` (it bumps `build` in
   the gallery's `manifest.pxf`; do not commit that).
2. Upload `wasm/MD3 Gallery.wasm` to the bucket as
   `gallery/<gallery commit>/gallery.wasm`. A new folder per build lets the
   file be cached forever, so set that header on upload:

   ```sh
   npx wrangler r2 object put "bellui-assets/gallery/<commit>/gallery.wasm" \
     --file "wasm/MD3 Gallery.wasm" --content-type application/wasm \
     --cache-control "public, max-age=31536000, immutable" --remote
   ```
3. Point `GALLERY_WASM` in `static/demo/index.html` at the new path, and copy
   any other changed files from `wasm/` into `static/demo/`.
4. Check that `curl -I` on the new URL shows `content-type: application/wasm`
   and that `cache-control`.

## License

Everything in this repository, the pages and the code in `examples/`, is
released under the [BSD 3-Clause license](LICENSE), the same as Bellui. The
vendored Hextra theme is MIT licensed; its license is in
[`third_party/hextra/LICENSE`](third_party/hextra/LICENSE).

Bellui began as a fork of [Fyne](https://fyne.io). Nothing here is copied from
Fyne's documentation, which is not published under an open license.
