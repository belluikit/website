---
title: Text input
description: Entry and its variants for passwords, multi-line text, numbers, search, choices and completion, plus validation and the RichEntry editor.
weight: 2
---

[`widget.Entry`](https://pkg.go.dev/github.com/belluikit/bellui/widget#Entry)
is the text field. Most of the other text inputs on this page build on it, so
what you learn about `Entry` (placeholder, callbacks, validation, styles)
applies to them too. `SearchSelect` and `RichEntry` are separate widgets.

{{< screenshot name="inputs" alt="The gallery's Inputs page: a filled and an outlined text field, check boxes and radio buttons" >}}

## Which one to use

| You want | Use |
| --- | --- |
| One line of free text | `NewEntry` |
| A secret, with a button to reveal it | `NewPasswordEntry` |
| Several lines, such as notes or a message | `NewMultiLineEntry` |
| A number, with typing limited to digits | `NewNumericEntry`, `NewIntegerEntry` |
| Free text with a list of common values to pick from | `NewSelectEntry` |
| A search box that filters as the user types | `NewSearchField` |
| One value from a long list, found by typing | `NewSearchSelect` |
| Suggestions under the caret while the user types | `Entry.ShowCompletion` |
| Text with bold, italic and other styled runs | `NewRichEntry` |
| A date or a date and time | `DateEntry`, `DateTimeEntry` (see [Pickers](../pickers/)) |

If the user must pick from a fixed list and may not type their own value, use
[`Select`](../selection/#select) instead.

## Entry

{{< example file="widgets/entry/main.go" region="basic" >}}

- `OnChanged` runs after every edit with the whole text.
- `OnSubmitted` runs when the user presses Enter or Return in a single-line
  entry. In a multi-line entry, Shift+Enter submits.
- `OnEscape`, when set, runs when the user presses Escape.
- `SetText` replaces the text and clears the undo history. `Text` holds the
  current text. `SetText` and `SetPlaceHolder` are safe to call from any
  goroutine.
- `Undo()` and `Redo()` step through the edit history. So do the keys: Cmd+Z
  undoes on a Mac, and Shift+Cmd+Z or Cmd+Y redoes. Elsewhere it is Ctrl+Z,
  and Shift+Ctrl+Z or Ctrl+Y. Letters typed in one go are one step; a paste,
  or typing after leaving the field and coming back, starts a new one.

With a mouse, a drag over the text selects it. On a phone or tablet, a finger
drag scrolls instead, as in native text fields: a multi-line entry scrolls its
own text, and once that cannot move further the page around it scrolls. To
select by touch, the user long-presses a word (a drag that follows extends the
selection) or moves the selection handles.

### Variants

{{< example file="widgets/entry/main.go" region="variants" >}}

- **Style.** `EntryStyleFilled` (the default) has a filled background.
  `EntryStyleOutlined` has a border and no fill.
- **Icon.** `SetIcon` shows an icon at the leading edge. It is decoration
  only and cannot be tapped. `ActionItem` holds an object for the trailing
  edge; the password entry puts its reveal button there. Disabling the entry
  disables its action item too, if the action item can be disabled, and
  `Enable` turns it back on.
- **Password.** `NewPasswordEntry` hides the characters and adds a button that
  reveals them. They are hidden again when the user leaves the field, switches
  to another window or puts the app in the background, and only one password
  field shows its text at a time. On a phone or tablet, and in a mobile
  browser, the field asks for the keyboard meant for passwords, which suggests
  nothing and learns nothing, whether the text is hidden or shown. Screen
  readers are never given the text.
- **Multi-line.** `NewMultiLineEntry` accepts new lines. Set `Wrapping` to
  `bellui.TextWrapWord` to wrap long lines, and `SetMinRowsVisible(n)` to
  make it at least `n` rows tall (3 by default).
- **Read-only.** `ReadOnly = true` stops editing but keeps the normal look,
  and the user can still focus, select and copy the text. Focusing it opens no
  on-screen keyboard. Undo, Redo, Cut, and the buttons and pop-ups of the
  entry variants (the clear button, the calendar, the drop-down) don't change
  it either. `RichEntry` and `SearchSelect` have `ReadOnly` too. `Disable()` instead
  stops editing and draws the entry in the disabled style. The user can still
  select and copy its text, but Tab skips it, and on a phone or tablet it
  shows no keyboard.
- **Alignment and style.** `Alignment` aligns the text, and `TextStyle` sets
  bold, italic or monospace for the whole entry.

### Colour parts of the text

Set `LineHighlighter` to colour parts of an entry's text as the user types. The
entry calls it with one line at a time, and it returns
[`widget.StyleRun`](https://pkg.go.dev/github.com/belluikit/bellui/widget#StyleRun)
values that together cover the line. This one colours quotations:

{{< example file="widgets/highlight/main.go" region="highlight" >}}

{{< example file="widgets/highlight/main.go" region="entry" >}}

- A run can set a theme colour (`ColorName`) or a fixed one
  (`ForegroundColor`), a background, bold, italic, an underline and a line
  through the text.
- The second value the function returns is passed back to it as `state` with
  the next line, for a style that continues across lines. The first line gets 0.
- A highlighted entry shows line numbers. `SuppressGutter` hides them.
- `Direction` lets a run read in its own direction. With
  `bellui.TextDirectionFirstStrong`, the run takes the direction of its first
  letter. An Arabic quotation in an English sentence then reads right to left
  with its punctuation at its own end, and the sentence around it stays in
  place. Neighbouring runs with the same `Direction` read as one piece.

To write code in, use the [code editor](/extensions/editor/) instead. It is
built on `Entry` and comes with highlighters for several languages.

## Validation

Set `Validator` to a function that returns an error for invalid text. A
[`bellui.StringValidator`](https://pkg.go.dev/github.com/belluikit/bellui#StringValidator)
is a `func(string) error`. The
[`data/validation`](https://pkg.go.dev/github.com/belluikit/bellui/data/validation)
package has ready-made ones: `NewRegexp`, `NewTime` and `NewAllStrings`,
which combines several.

{{< example file="widgets/validation/main.go" region="validate" >}}

The entry shows its state at the trailing edge:

- valid, non-empty text gets a check mark;
- invalid text gets an error mark, but only once the user has edited the
  entry and moved focus away, so a half-typed value is not flagged.

Set `AlwaysShowValidationError` to show an error before the user has typed
anything. Set `ValidateWithBorder` to show errors as a thicker border in the
error colour instead of the icon.

`Validate()` runs the validator now and returns its error, which is useful
before you save:

{{< example file="widgets/validation/main.go" region="check" >}}

`SetValidationError` sets the error shown until the next edit, for example an
error your server returned. Inside a [Form](../forms/), the form collects these
errors and disables its submit button while any field is invalid.

## Numbers

{{< example file="widgets/special-entry/main.go" region="numeric" >}}

[`NumericEntry`](https://pkg.go.dev/github.com/belluikit/bellui/widget#NumericEntry)
right-aligns its text and ignores keys that cannot be part of a number,
including in pasted text. `NewNumericEntry` accepts decimals and
`NewIntegerEntry` accepts whole numbers.

- `OnValueChanged` runs with the parsed number when the text changes to a
  valid number. Do not assign `OnChanged` on a `NumericEntry`: it replaces
  the handler that drives `OnValueChanged`.
- `Value()` returns the current number, or an error if the text is not one.
  `SetValue` writes a number.
- `SetBounds(min, max)` sets `Min` and `Max`. A value outside them is a
  validation error such as "minimum is 1". Pass `math.Inf(-1)` or
  `math.Inf(1)` to remove a bound.
- `AllowNegative` and `AllowFloat` control whether a minus sign and a
  decimal point are accepted. `NewNumericEntry` sets both to true.
  `NewIntegerEntry` sets `AllowNegative` to true and `AllowFloat` to false. `LocaleFormat` uses the
  locale's decimal separator instead of a dot.

For a number the user nudges up and down, see [SpinBox](../selection/#spinbox).

## Choices and search

{{< example file="widgets/special-entry/main.go" region="choice" >}}

- [`SelectEntry`](https://pkg.go.dev/github.com/belluikit/bellui/widget#SelectEntry)
  is an entry with a drop-down button listing `options`. The user can pick an
  option or type anything else. `OnOptionSelected` runs only for a pick, never
  for typing. `SetOptions` changes the list.
- [`SearchSelect`](https://pkg.go.dev/github.com/belluikit/bellui/widget#SearchSelect)
  looks like a `Select`. Tapping it opens a pop-up with a search box that
  filters the options. `Preferred` options are listed first, above a divider.
  `ClearSelected` empties the choice. From the keyboard, Tab reaches it, and
  Space, Up or Down opens the list. While the user types in the search box, Up
  and Down move through the options and Return picks one. A read-only
  `SearchSelect` doesn't open its list; `SetSelected` still sets the value.

{{< example file="widgets/special-entry/main.go" region="search" >}}

[`SearchField`](https://pkg.go.dev/github.com/belluikit/bellui/widget#SearchField)
is an entry with a search icon, a clear button and the placeholder
"Search...". The function you pass to `NewSearchField` is its own `OnChanged`
and runs each time the text changes, which suits live filtering. `OnSearched`
runs when the user presses Enter. A `Validator` you set works as on any
entry.

## Completion

`Entry.ShowCompletion(title, items)` opens a suggestion list just below the
caret, or above it when there is no room. Your code decides what to suggest,
usually from `OnChanged`. Passing no items hides the list. When the user
accepts an item with Enter, Tab or a tap, `OnCompletionSelected` receives
it. Space types a space into the entry.

{{< example file="widgets/special-entry/main.go" region="completion" >}}

While the list is open the user keeps typing into the entry, and the arrow
keys move through the suggestions. A
[`CompletionItem`](https://pkg.go.dev/github.com/belluikit/bellui/widget#CompletionItem)
can also carry an `Icon`, a short `Detail` and longer `Documentation`
(optionally Markdown), which is shown in a panel beside the list.
`CompletionPopup` is the same list as a standalone widget, for editors that
manage their own caret.

## RichEntry

[`RichEntry`](https://pkg.go.dev/github.com/belluikit/bellui/widget#RichEntry)
is an editor whose content is a list of styled
[`RichText`](../text/#richtext) segments instead of one string. It supports
typing, selection, undo and redo, input methods, images, and word wrapping
through `Wrapping`.

{{< example file="widgets/richentry/main.go" region="rich" >}}

- `SetSegments` replaces the content and `Segments()` returns it. Treat the
  returned slice as read-only.
- `ApplyStyle` styles the current selection. With nothing selected it sets
  `TypingStyle`, the style for the next characters typed.
- `String()` returns the plain text. `OnChanged` runs after each edit, and
  `OnContentChanged` receives the segments.
- `InsertImage` and `InsertInlineImage` add an image as a block or within a
  line of text.
- `Disable()` dims the text and images and stops all input, including focus.
  Unlike a disabled `Entry`, its text cannot be selected or copied while it
  is disabled. `Enable()` brings back the selection it had.

On a phone or tablet, a finger drag over a `RichEntry` scrolls the page around
it. Long-press to select, as in an `Entry`.

`RichEntry` is newer than `Entry` and has fewer features. It has no
validator, placeholder or completion, and images added with `SetSegments` are
shown but the caret cannot stop on them yet. For plain text, use `Entry`.
