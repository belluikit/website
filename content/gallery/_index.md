---
cascade:
  type: docs
title: Gallery
description: The MD3 Gallery is a Bellui app that shows the Material Design 3 widgets, the extensions and the theme system, one page per topic.
weight: 4
---

The MD3 Gallery is a showcase app built with Bellui. Each page shows one group
of widgets in a running window: buttons, inputs, navigation, sheets, dialogs,
type styles and themes. It also shows the [extensions](/extensions/): charts,
the data grid, the code editor, the graph editor and the media players. Most
screenshots on this site were taken from it.

{{< screenshot name="actions" alt="The gallery's Actions page, with the navigation drawer button and page title on the left of the top bar and five action icons on the right" >}}

The source is at [github.com/belluikit/gallery](https://github.com/belluikit/gallery):

```sh
git clone https://github.com/belluikit/gallery.git
cd gallery
```

{{< callout >}}
**Try it now:** the gallery runs in your browser at [bellui.com/demo](/demo/)
(Chrome or Edge; the first load downloads about 64 MB).
{{< /callout >}}

## Run it

You need Go and the platform setup from [Prerequisites](/develop/prerequisites/).
Then, in the checkout:

```sh
go run .
```

On desktop the window opens at 900 × 650 with the
[developer inspector](/docs/advanced/devtools/) turned on.

To see the app as it looks on a phone, without a phone, add the `mobile`
build tag:

```sh
go run -tags mobile .
```

Bellui then uses its [mobile driver](/docs/platforms/mobile/) on your computer.
The gallery notices and changes its layout: the window is not resized, the
inspector stays off, and wide pages scroll sideways as well as up and down
instead of forcing a desktop width.

To run it in a browser, install the `bellui` command and serve the checkout:

```sh
go install github.com/belluikit/bellui/cmd/bellui@{{% version %}}
bellui serve
```

If `go install` says the module does not contain the package, see
[If the install fails](/docs/packaging/#if-the-install-fails).

Then open <http://localhost:8080> in a browser with WebGPU, such as Chrome or
Edge. The first load downloads a large WebAssembly file (about 64 MB
uncompressed), so give it a moment. The Audio Player, Clair, Code Assistant
and Media Player pages are not in the web build. See
[Web](/docs/platforms/web/) for building static files and for what a browser
without WebGPU shows.

### The top bar

The menu button on the left opens a navigation drawer listing every page. The
five buttons on the right, in order:

| Button | What it does |
| --- | --- |
| Account | Opens a sign-in dialog with buttons for Google, Microsoft, Apple, GitHub, Okta and a custom provider |
| Light or dark | Switches the theme between light and dark |
| Grid | Switches between the default theme and the dense theme |
| Three dots | Switches the whole app between left-to-right and [right-to-left](/docs/theming/right-to-left/) layout |
| Info | Opens the [About dialog](/docs/dialogs/about/) built from the app's metadata |

### Package it

The gallery is packaged like any Bellui app, with the
[`bellui` command](/docs/packaging/). Its `manifest.pxf` gives the app ID
`io.bellui.md3gallery`, the name "MD3 Gallery" and the icon `Icon.png`; see
[App metadata](/docs/packaging/metadata/) for the file format.

```sh
bellui package
```

For Android, the repository has `scripts/android-build.sh`. It runs
`bellui package -os android/arm64`, re-packs and signs the APK with the debug
key, and with `--install` installs and starts it on a connected device
through `adb`. It needs the Android SDK and NDK.

## Platforms

Most pages build everywhere, Android and the web included. Build tags leave
some out, along with the libraries they use:

| Page | Left out of |
| --- | --- |
| Clair, Code Assistant | Android and web builds |
| Camera, Media Player, Video Player | Android and web builds |
| Audio Player | Web builds |

The media pages use [x/mmedia](/extensions/mmedia/), which links FFmpeg
through cgo, so they cannot be built for the web.

## Tour

The pages are listed in the order the drawer shows them, which is
alphabetical.

### Actions

Every kind of button. The five button styles (filled, filled tonal, elevated,
outlined and text), a floating action button in its standard and extended
forms, icon buttons in four styles, red buttons for destructive actions in
the text, outlined and filled styles and in every icon button style, a
segmented button, a group of connected buttons, and a split button with a
menu. Share and Block buttons carry the theme's share and blocked-contact
icons; Block turns into Unblock and back. See
[Buttons and actions](/docs/widgets/buttons/).

The screenshot at the top of this page is the Actions page.

### Animated GIF

A rotating-earth GIF played by `widget.AnimatedGif`, at the frame delays
stored in the file. A toolbar above it has a two-state button that pauses
and resumes the animation, and a refresh button that stops and starts it.

### Audio Player

The audio-only player from [x/mmedia](/extensions/mmedia/). A drop-down picks
a short bundled clip in MP3, AAC, Ogg Vorbis, Opus, FLAC or WAV. You can also
type an `http` or `https` address, of a file or an HLS playlist, or open a
local file. Loop and Auto-play check boxes apply to the player. Below it, the
current position and a log of what the player reports: opening, the end, and
errors, and a line with the sound output's delay, which the time shown
already allows for. A phone build plays fewer formats than a desktop build;
see [Formats](/extensions/mmedia/#formats).

A Network buffer card plays the clip from a small web server inside the app,
on this device only, with the buffer settings in force and a "Metered
network" switch between two of them. A Layers card plays a scale with a drone
under it as one song, each with its own volume slider. See
[Files on the network](/extensions/mmedia/#files-on-the-network).

### Auth

A button that opens the same sign-in dialog as the account button in the top
bar. The provider buttons are set up with a demonstration client ID. See
[Sign-in](/docs/advanced/auth/).

### Camera

Not in Android or web builds. A camera picker from
[x/mmedia](/extensions/mmedia/) and a live preview of the camera you choose.
Building the page opens no camera. Where the system lists its cameras (Linux
and Windows) the picker fills at once; on macOS a Scan button opens each
camera in turn to find them.

### Charts

{{< screenshot name="charts" alt="The Charts page, Basic tab: a line chart with a target line and a shaded band, and smooth stacked areas" >}}

The charts extension in ten tabs: Basic, Bars, Financial, Hierarchical,
Specialized, Advanced, Drilldown, 3D, Trading and Geo. They cover line, bar,
scatter, pie, candlestick, heatmap, radar, gauge, funnel, box plot, treemap,
Sankey, sunburst, graph, tree and parallel charts, 3D bars, scatter, surfaces
and lines, and maps. The Bars tab has bars side by side, horizontal bars on a
category Y axis, and a chart coloured by a visual map with timeline controls
that step through the months. The Trading tab has a chart that streams a new
point every half second, a switch that fits the Y axis to the zoom, and a
chart with a toolbar of drawing tools, where a switch keeps the tool after a
drawing. The Geo tab
has a field for a map
tile URL or API key. See [Charts](/extensions/charts/).

### Choice

A chip group of filter chips that wrap into rows, a group of check boxes for
a set, and a spin box: a number with step buttons. See
[Selection controls](/docs/widgets/selection/).

### Clair

Not in Android or web builds. A search box over an index of Bellui's `widget` and
`container` packages, built with [Clair](/tools/clair/). Type a query and
press Enter to see matching declarations with their signatures and doc
comments. The first search builds the index in your system's temporary
folder. To do that it needs a Bellui source checkout, either next to the
gallery (`../bellui`) or under `$GOPATH/src/github.com/belluikit/bellui`.

### Code Assistant

Not in Android or web builds. A small Go program with deliberate mistakes in an editor, next
to a chat. You ask a question, and the assistant answers through Anthropic's
API using [Clair](/tools/clair/), with the program and matching Bellui API
entries included. It needs your own Anthropic API key, entered on the page
and stored in the app's preferences. You can load the list of available
models and choose one. Like the Clair page, it needs a Bellui source
checkout to build its index, and shows an error instead of the editor when it
cannot find one.

### Code Editor

{{< screenshot name="code-editor" alt="The Code Editor page: a Starlark script with line numbers, fold arrows and diagnostic markers in the gutter" >}}

The code editor extension, editing a Starlark script. It shows syntax
highlighting, a gutter with line numbers, breakpoints and fold arrows, error
and warning markers with wavy underlines, completion, hover help, signature
help, go-to-definition, a find bar, and a secret hidden behind a redaction
box. Buttons fold and unfold every region, and another swaps in a
50,000-line file to show that large files stay responsive. A help line above the editor lists the keyboard shortcuts. See
[Code editor](/extensions/editor/).

### Communication

{{< screenshot name="communication" alt="The Communication page with badges, snackbar buttons and progress indicators" >}}

Ways to tell the user something. Badges with a dot or a count, snackbars with
and without an action, determinate and indeterminate progress bars, an
activity spinner, skeleton loading placeholders, a tooltip, and a toast.
Buttons open the standard dialogs: confirm, information, a form with one
field, file open, file save and folder open, a dialog sized as a share of the
window with a cap, and one without a title. See
[Feedback](/docs/widgets/feedback/) and [Dialogs](/docs/dialogs/).

### Containers

Doc tabs you can close and add, windows inside the window, panels with
dividers you drag, pages pushed and popped, a part of the window laid out
right to left, content clipped to a shape, a card whose whole content fades as
one, a group drawn see-through, a part that redraws on its own, and a grid
whose columns turn into rows on a narrow window. See
[Containers](/docs/layout/containers/).

### Containment

{{< screenshot name="containment" alt="The Containment page: a tree view on the left and elevated, filled and outlined cards on the right" >}}

The three card styles, a carousel, a bottom sheet, a side sheet, a divider and
a list. On the left, a tree view whose items you can rename, delete, and drag
to reorder or to move into another folder. On a touch screen, a drag on an
item scrolls the tree; long-press the item first to move it. See [Containment and overlays](/docs/widgets/containment/).

### DAG Editor

The graph extension, [x/dag](/extensions/dag/), with a data pipeline on the
canvas: styled nodes, a group and an attached note. Drag to pan, and pinch
or scroll to zoom. Tap a node to show its fields in the Properties tab, and
use the Add node tab to tap or drag a component onto the canvas. Right-click
a node, or long-press it on a touch screen, for a menu that renames or
deletes it. The buttons above undo, redo, delete the selection, arrange the
nodes, and add a group or a note. Clearing the Editable check box makes the
canvas read-only. On a phone, the tabs sit below the canvas.

### Data Grid

{{< screenshot name="data-grid" alt="The Data Grid page, Sort and Filter tab: a table of stock symbols with a quick filter box and an Export CSV button" >}}

The data grid extension in eleven tabs. Sort and filter with a quick filter
box and CSV export; sparklines in cells; column groups, hiding, pinning,
sizing, a column that takes the width the others leave, and alignment; row
grouping and pagination; a pivot table; tree data; cell editing with undo and
redo; selection; a 100,000-row data set; rows you drag to reorder; and an
inbox whose rows you swipe to reply, delete or mark read. See
[Tables](/extensions/tables/).

### File Transfer

A client for an [Uploader](/tools/uploader/) server. Type the server's
address (it starts as `localhost:9090`) and connect. Then pick a file to
upload, and save the uploaded file somewhere else to download it. A progress
bar follows each transfer, and a failed download shows the session ID to
resume it with. The page needs a running Uploader server.

### File Tree

A file browser rooted at your home folder, built with `widget.FileTree`. A
switch shows or hides hidden files. The tree watches the folders it shows, so
a file you create in another app appears on its own. Selecting a file shows
its path below the tree.

### Font Picker

A font picker inline on the page, listing the fonts installed on the system,
and a button that opens the same picker as a pop-up. Both show what you
picked: family, size, weight, and bold, italic and underline.

### Gestures

A card you swipe: left or right throws it off, down carries it over the
widgets below and springs it back. A box that only reports swipes, a context
menu on right-click, a speed-dial menu, and your own widget with Bellui's
pressed ripple. A Trackpad and Pinch pad moves a square with a scroll and says
where the gesture stands (began, moving, coasting, fingers lifted), zooms it
with a pinch or Ctrl and the wheel, and shows a drag's speed. A switch
disables the swipe areas, the speed-dial button and the tile. See
[Input events](/docs/concepts/input-events/).

### Inputs

{{< screenshot name="inputs" alt="The Inputs page with filled and outlined text fields, checkboxes and radio buttons" >}}

Filled and outlined text fields, checkboxes and radio buttons, switches,
sliders (continuous, with tick marks, and a range slider), filter and assist
chips, numeric and integer fields, a search field, a drop-down, and buttons
that open the date, time, and date-and-time pickers. See
[Text input](/docs/widgets/text-input/),
[Selection controls](/docs/widgets/selection/) and
[Pickers](/docs/widgets/pickers/).

### Media Player

The video player from [x/mmedia](/extensions/mmedia/), playing a bundled
six-second test video in a loop. "Open file…" plays a file of your own
instead.

### Navigation

{{< screenshot name="navigation" alt="The Navigation page with a navigation bar, a navigation rail and a top app bar" >}}

A navigation bar, a navigation rail, a top app bar and a bottom app bar with a
floating action button, tabs, a navigation drawer that slides in, with a
switch that disables it, and a toolbar. See [Navigation](/docs/widgets/navigation/).

### Pickers

A wheel picker you spin, whose middle item is the choice; a time picker with a
clock dial, in place on the page; and date entries you type into or fill with
a button. See [Pickers](/docs/widgets/pickers/).

### Responsive

Coloured tiles in a responsive layout. Each tile declares how much of a row
it takes in each window size class, so the grid reflows as you resize the
window: full width on a narrow window, halves on a medium one, quarters on a
wide one. A label shows the current width and size class. See
[Responsive layouts](/docs/layout/responsive/).

### Scrolling

Three scrolling cases side by side: a list of 50,000 rows, a 5,000-line text
editor with wrapping off so both scroll bars are active, and word-wrapped text
with a switch for the space reserved for the scroll bar. Text at the top
suggests things to try. See [Scrolling](/docs/layout/scrolling/).

### Structure

Sections that expand, a table that scrolls, a tree whose branches open and
close, tiles that wrap and scroll, a scroll indicator, an icon for a file's
type, and a status bar of short messages. See
[Collections](/docs/widgets/collections/).

### Text

A select entry you type into or pick from, a drop-down you can search,
suggestions as you type, editable text with styles, read-only styled text,
and a monospaced grid of cells. See [Text](/docs/widgets/text/) and
[Text input](/docs/widgets/text-input/).

### Theme

{{< screenshot name="theme" alt="The Theme page with the theme selector: system, light and dark options and a row of primary colours" >}}

The [theme selector](/docs/theming/theme-selector/): system, light or dark,
and a primary colour, applied to the running app as you choose. The gallery
saves your choice in its own preferences and restores it at the next start,
without changing the settings of other Bellui apps.

### Typography

{{< screenshot name="typography" alt="The Typography page listing the Material Design 3 type styles from Display Large down" >}}

All fifteen Material Design 3 type styles, from Display Large to Label Small.
Each shows a sample and its size and weight in the current theme. See
[Fonts and typography](/docs/theming/typography/).

### Video Player

Not in Android or web builds. The bare video surface from
[x/mmedia](/extensions/mmedia/), with no controls of its own: the page adds
Play, Pause and Stop buttons and a clock. It reads the bundled sample from
memory, where the Media Player page opens it by path. A "Without audio"
switch opens the video again without its sound track.
