---
title: Right-to-left languages
description: Translate an app into Arabic, Hebrew, Persian or Urdu, what Bellui mirrors for you, what it does not, fonts, and mixed-direction text.
weight: 4
---

Arabic, Hebrew, Persian and Urdu are written from right to left (RTL). An
app in one of them should read from right to left too: the back button on
the right, labels on the right of their fields, the first item of a row on
the right. Bellui does most of this for you, from the user's locale. This
page covers what you still have to do as a translator, and what to check.

{{< screenshot name="localisation-rtl" alt="An order form in Arabic. The back arrow and the title are on the right of the top bar and the arrow points right. Field labels are on the right of their fields, the check box is on the right of its label, and the Previous button is to the right of Next. The progress bar fills from the right. A line mixes Arabic with the Latin text Bellui 1.0 and the number 1024, and ends with its full stop on the left." >}}

The screenshot is the example program further down.

## The direction comes from the locale

You do not need to call anything to get a right-to-left layout. At startup
Bellui reads the user's locale from the operating system. When that locale
is written in a right-to-left script, every window is laid out right to
left. The scripts are Arabic, Hebrew, Syriac, Thaana, N'Ko, Samaritan,
Mandaic, Mende Kikakui, Adlam, Hanifi Rohingya and Yezidi. So `ar`, `he`,
`fa`, `ur`, `ps`, `yi`, `ckb`, `sd`, `ug` and `dv` are right to left, and so
is any locale with an explicit script, such as `pa-Arab`.

The direction follows the same locale as dates and numbers, and it changes
with it:

- [`lang.SetLocale`](https://pkg.go.dev/github.com/belluikit/bellui/lang#SetLocale)
  changes translations, formats and direction together, and lays out every
  window again. See [Switching language](../switching-language/).
- [`lang.IsRTLDirection`](https://pkg.go.dev/github.com/belluikit/bellui/lang#IsRTLDirection)
  tells you the direction in use.
  [`lang.IsRTLLocale`](https://pkg.go.dev/github.com/belluikit/bellui/lang#IsRTLLocale)
  tells you whether a given locale is right to left.
- [`bellui.SetLayoutDirection`](https://pkg.go.dev/github.com/belluikit/bellui#SetLayoutDirection)
  overrides the locale for the whole app. You need it only to force a
  direction, for example to test your layout before you have translations.
  [Right-to-left layout](/docs/theming/right-to-left/) in the Theming section
  covers it, and how to keep one part of a window in a fixed direction.
- On Android, the "Force RTL layout direction" developer option mirrors the
  app as it does native apps, whatever the language, and switching it applies
  at once. It is a quick way to check a layout on a phone.
  `SetLayoutDirection` still wins over it.

{{< callout type="warning" >}}
The direction follows the locale, not your translations. A user whose system
is set to Arabic gets a mirrored layout even if your app has no Arabic
translation, so they see English text laid out right to left. If you have
not translated the app yet, keep it left to right with
`bellui.SetLayoutDirection(bellui.DirectionLTR)` at startup.
{{< /callout >}}

## Translating

Add a translation file for each language, as for any other language: see
[Translations](../translations/). Two things matter more for right-to-left
languages.

**Translate Bellui's own text too.** Bellui ships its own text, such as
"Cancel", "OK", the month and weekday names of the date picker and the
items of the text edit menu, in 15 languages. Arabic, Hebrew, Persian and
Urdu are not among them. Your file can translate these messages, because
Bellui looks them up the same way as yours: add the IDs from Bellui's
English file,
[`lang/translations/base.en.pxf`](https://github.com/belluikit/bellui/blob/{{% version %}}/lang/translations/base.en.pxf),
to your own. The month names use IDs such as `march`, and the weekday
initials at the top of the calendar use IDs such as `monday.narrow`. Each
message you leave out shows in English.

**Ship each language you mean to support.** When the user's language has no
file, Bellui uses English. It does not pick another language that shares the
script: a Persian, Urdu or Uyghur user of an app with an Arabic file but no
file of their own sees English, not Arabic. The one exception is the main
language of the user's region: a Chechen user in Russia gets your Russian
file.

## Example

This app loads an Arabic translation and forces the Arabic locale, so it
shows right to left on any machine. A real app leaves the locale to the
system:

{{< example file="localisation/rtl/main.go" region="locale" >}}

The interface is built with ordinary widgets and containers. Nothing in it
is specific to right-to-left layout:

{{< example file="localisation/rtl/main.go" region="ui" >}}

The translation file maps the English text to Arabic. It also translates
Bellui's own "Cancel" and "OK":

{{< example file="localisation/rtl/translations/ar.pxf" lang="text" >}}

## Fonts

None of Bellui's bundled text fonts has Arabic or Hebrew letters. When a
letter is missing from the theme's font, Bellui looks in this order:

1. Fonts you registered with
   [`bellui.RegisterFontFallback`](https://pkg.go.dev/github.com/belluikit/bellui#RegisterFontFallback).
2. The fonts installed on the system.

Desktop systems usually have Arabic and Hebrew fonts, so text shows without
any work. A browser (WebAssembly) build has no system fonts to search, so
there you must ship a font with the app and register it. Register it once,
before you build the interface. This example loads the font from a file next
to the app and carries on without it when the file is missing:

{{< example file="localisation/rtl/main.go" region="font" >}}

For a browser build, embed the font file with `//go:embed` and wrap the
bytes in a resource with
[`bellui.NewStaticResource`](https://pkg.go.dev/github.com/belluikit/bellui#NewStaticResource)
instead of loading it from a path. A registered font is also how you get the
same letter shapes on every platform. Pick a font that covers every script your translations use, such
as Noto Sans Arabic or Noto Sans Hebrew.

## Letter shapes and text direction

Bellui shapes text with HarfBuzz, so Arabic letters join and take the
right form for their position in the word. This does not depend on any
setting: it comes from the text itself.

The *base direction* of a paragraph decides where it starts and where
neutral characters such as spaces and punctuation go. In Bellui it comes
from the layout direction, not from the text, unless you ask for that. In an
Arabic app every label and entry starts on the
right, even one holding English text. For a piece of text whose direction
differs from the interface, set `Direction` in its
[`bellui.TextStyle`](https://pkg.go.dev/github.com/belluikit/bellui#TextStyle)
to `bellui.TextDirectionLTR` or `bellui.TextDirectionRTL`, or to
`bellui.TextDirectionFirstStrong` to take it from the text's first letter. `Language` in the
same style overrides the language used for shaping, which selects
language-specific letter forms where the font has them. Left empty, it
follows the locale.

In an [`Entry`](https://pkg.go.dev/github.com/belluikit/bellui/widget#Entry),
the left and right arrow keys move the cursor in the direction the text
appears on screen, not through the characters in stored order.

### Mixed Arabic and Latin text

A line can mix right-to-left text with Latin words, digits and punctuation.
Bellui orders its pieces by the Unicode Bidirectional Algorithm, as browsers
do. This holds for labels, entries, rich text and `canvas.Text`, and the cursor
and the selection follow the same order.

The order depends on the base direction, so the same text can look different in
a right-to-left app. "Hello world!" in an Arabic app shows its exclamation mark
on the left, because punctuation at the end of a line belongs to the paragraph,
not to the English words. To keep such a line in its own direction, set its
`Direction`:

- `bellui.TextDirectionLTR` when you know the text is left to right.
- `bellui.TextDirectionFirstStrong` when the text comes from users or data. It
  takes the direction of its first letter. See
  [Text direction](/docs/theming/right-to-left/#text-direction).

## What mirrors

Under a right-to-left layout, Bellui mirrors:

- **Containers and layouts.** `HBox`, `Border`, `Grid`, `Form`, the
  responsive layout, the wrapping layouts (`RowWrapLayout`, `GridWrapLayout`)
  and the flex boxes place their first child on the right. A wrapping layout
  starts each new row at the right edge too. A form puts its labels on the
  right of the fields.
- **Split containers.** A horizontal `Split` puts its leading pane on the
  right, and a horizontal `Paned` its first pane. Dividers drag the way the
  layout reads, and `Split.Offset` is still the leading pane's share.
- **Text alignment.** Text aligned to the leading edge, the default for
  labels and entries, sits on the right.
- **Widgets laid out in a row**, among them the top and bottom app bars, the
  navigation bar, app tabs, chips and chip groups, check boxes, radio
  buttons, check and radio groups, segmented buttons, button groups, split
  buttons, spin boxes, the carousel and the status bar. A radio button sits
  on the right of its label, and a horizontal radio or check group puts its
  first option rightmost. A
  button with an icon puts the icon on the right of its text. `Select`
  shows its arrow on the left.
- **Button alignment.** `ButtonAlignLeading` puts a button's icon and text
  at the right edge, and `ButtonAlignTrailing` at the left. `Accordion`
  headers start at the right.
- **Sliders and progress bars.** A horizontal `Slider`, `RangeSlider`,
  `ProgressBar` and `ProgressBarInfinite` run from the right: the minimum is
  at the right end and a bar fills leftwards.
- **Lists, tables and trees.** A selected `List` row's accent bar is at its
  right edge. A `Table` puts its header column and sticky columns at the
  right, with column 0 beside them, and an overflowing table opens at its
  first columns. `Tree`, `FileTree` and `TreeView` rows indent from the
  right, with the expand arrow, indent guides and loading indicator mirrored.
  A `TreeView`'s hover buttons are at the left end of the row.
- **Menus.** A menu item's check mark, icon and label start on the right,
  and its shortcut and submenu arrow sit on the left. Submenus open to the
  left of their item, or to the right when there is no room. In a pop-up
  menu, Left opens a submenu and Right closes it.
- **The navigation drawer** opens from the right by default, and each row
  starts at the right: the icon against the right edge, the label to its left.
- **Directional icons.** 21 theme icons are drawn mirrored, so a back arrow
  points right. Among them are back and next, reply and forward, send, undo
  and redo, copy, login and logout, help, list and the volume icons. The list
  is on [Icons](/docs/theming/icons/#directional-icons).
- **The date picker.** The week runs from the right, and the previous-month
  button is on the right.
- **Charts.** The title, legend, buttons and tooltip of an
  [`x/charts`](/extensions/charts/) chart are mirrored.
- **Keyboard.** Tab moves focus through each row from right to left. In a
  `Select`, a `GridWrap` and a `Table`, the left and right arrow keys swap.
  On a slider, the Left arrow raises the value. In a tree, Left opens a
  branch, and Right closes it or goes to the parent.
- **Scrolling.** A horizontally scrolling area starts at its right-hand end.
  The vertical scroll bar is on the left, in every scroller, including
  lists, tables, trees and multi-line entries.

## What does not mirror

These keep their left-to-right arrangement in a right-to-left app. Check
each one you use:

- **All other icons**: media controls such as play, fast forward and skip,
  and every icon or image you supply. Mirror your own artwork yourself when
  it points in a reading direction.
- **A chart's plot.** The plot, the axes and their labels stay left to right.
- **Code.** The [code editor](/extensions/editor/) keeps its lines, gutter and
  scroll bar left to right. A string or comment written in Arabic or Hebrew
  reads right to left inside its line.
- **Times.** The time and the clock dial in the time picker read the same in
  both directions.
- **Your own layouts and drawings.** Objects you position yourself, in a
  custom layout or a container without a layout, stay where you put them.
  [Custom layouts](/docs/theming/right-to-left/#custom-layouts) explains how
  to mirror them.

A widget that mirrors can be kept left to right: wrap it in a
[`DirectionScope`](/docs/theming/right-to-left/#keep-part-of-the-window-in-one-direction)
with `bellui.DirectionLTR`. A media player's seek bar is a common case.

## Numbers and dates

Formats follow the locale, separately from translations. For example,
`lang.FormatDecimal` writes 1234.5 as ١٬٢٣٤٫٥ for `ar` and as ۱٬۲۳۴٫۵ for
`fa`. See [Formats](../formatting/). The month and weekday names in the date
picker are translations, not formats, so they need the IDs described in
[Translating](#translating).

The full program:

{{< example "localisation/rtl/main.go" >}}
