---
title: Tables
description: A data grid with sorting, filtering, editing, pinned and grouped columns, row grouping, tree data, master-detail rows, row reordering, swipe actions, sparklines, and export to CSV, Excel, PDF and PXF.
weight: 2
---

`x/tables` provides
[`DataGrid`](https://pkg.go.dev/github.com/belluikit/bellui/x/tables#DataGrid),
a spreadsheet-like table for large data sets. It only creates widgets for the
cells you can see, so it scrolls through hundreds of thousands of rows. Users
can sort, filter, resize, reorder and pin columns, select rows or cells, edit
values, copy and paste, move rows, and swipe a row to reveal its actions.
Sorting, filtering, selection, editing and column changes are also available
from code.

{{< screenshot name="data-grid" alt="The gallery's data grid page" >}}

## Install

```sh
go get github.com/belluikit/bellui/x/tables@{{% version "bellui/x/tables" %}}
```

## A first grid

A grid needs three things: the column definitions, a function returning the
number of rows, and a function returning one row. The grid never copies your
data; it calls the functions when it needs a row.

A row can be a struct, a pointer to a struct, or a `map[string]any`:

{{< example file="extensions/tables/basic/main.go" region="rows" >}}

Each column's `Field` names a struct field or a map key:

{{< example file="extensions/tables/basic/main.go" region="grid" >}}

The full program builds 100,000 orders. The grid creates cells only for the
rows in view and reuses them as you scroll.

- `HeaderName` is the header text. It defaults to `Field`. Set
  `HideHeaderText` to leave the header blank; see [Columns](#columns).
- `Type` chooses how the column draws, sorts and filters its values:
  `ColumnText` (the default), `ColumnNumber`, `ColumnDate` or
  `ColumnBoolean`.
- `Width` is in pixels. `Flex` instead gives the column a share of the width
  the other columns leave, by its factor, like a flex-grow factor. See
  [Column widths](#column-widths).
- `Align` places the text of a text, number or date column, in its cells and
  its header: `AlignStart`, `AlignCenter` or `AlignEnd`. The start is the
  left, or the right in a right-to-left layout. The zero value, `AlignAuto`,
  puts numbers at the end and other values at the start, and every header at
  the start.
- `ValueFormatter` turns a value into display text. Without one, the column's
  renderer shows the raw value: `fmt.Sprint` for text and number columns, and
  the `2006-01-02` layout for `time.Time` values in date columns.
- `Field` accepts dot notation for nested values, such as `"address.city"`.
  For anything else, set `ValueGetter` to a function that extracts the value
  from the row.

`grid.Options` holds the grid-wide settings: `RowAlternation` stripes the rows,
`ShowStatusBar` adds a footer with the row count, the selection count and the
current page, and `Density` chooses compact, comfortable or spacious row
spacing. When your data changes, call
[`RefreshData`](https://pkg.go.dev/github.com/belluikit/bellui/x/tables#DataGrid.RefreshData)
so the grid reads it again.

A grid scrolls its own rows, so it works best where the layout gives it room, as
the window does here. In a layout that gives each child its minimum size, such
as a `VBox` on a scrolling page, it would show only its header and three rows.
[`SetMinSize`](https://pkg.go.dev/github.com/belluikit/bellui/x/tables#DataGrid.SetMinSize)
asks for more. An axis you leave at 0 keeps its default:

{{< example file="extensions/tables/clicks/main.go" region="minsize" >}}

## Sorting and filtering

Tap or click a header to sort by that column; tap again to reverse or clear
the sort. This works with a finger as well as a mouse. Shift-click adds the
column to a multi-column sort. Right-click a header for a menu with sort,
filter, pin and hide commands. The menu's filter matches cells
containing the text you type. `Options.FloatingFilters` also adds a filter field
under every header.

From code, use the grid's
[`GridAPI`](https://pkg.go.dev/github.com/belluikit/bellui/x/tables#GridAPI),
returned by `grid.API()`:

{{< example file="extensions/tables/sortfilter/main.go" region="sortfilter" >}}

`SortingOrder` changes the directions a header tap goes through, in order,
for one column, or for every column through `DefaultColDef`. Leave
`SortNone` out of it and the column never goes back to unsorted, which suits
a list that should always be sorted by that column. Unset, the order is
ascending, descending, none.

{{< example file="extensions/tables/sortfilter/main.go" region="order" >}}

A column filter is any `func(value any) bool`. The
[`filter`](https://pkg.go.dev/github.com/belluikit/bellui/x/tables/filter)
package has ready-made ones: `TextFilter`, `NumberFilter`, `DateFilter` and
`SetFilter`, each with a `Matches` method you can pass directly. Set
`Comparator` on a column to sort it your own way. Set `Sortable` or
`Filterable` to a false value to turn either off for a column.

{{< callout type="info" >}}
Columns are sortable, filterable and resizable unless you say otherwise. If you
set `grid.DefaultColDef`, though, its fields become the defaults for every
column, and a zero `DefaultColumnDef` has all of them false. Set every field
you want on, not only the one you came to change.
{{< /callout >}}

## Selection

`grid.SelectionMode` chooses what a click selects: `SelectionSingleCell` (the
default), `SelectionMultiCell`, `SelectionSingleRow`, `SelectionMultiRow` or
`SelectionNone`. With multi-row selection, shift-click selects a range and
ctrl-click or cmd-click toggles one row. With multi-cell selection, a click
selects one cell, ctrl-click or cmd-click adds or removes a cell, and
shift-click selects the rectangle from the last clicked cell.
`grid.API().SelectedCells()` lists the selected cells. Each cell's `Row` is
an index into your data, like the selected rows.

`Options.CheckboxSelection` adds a column of checkboxes, one per row. It is
the first column that scrolls, after any pinned-left columns. A tap on a
row's checkbox toggles that row. With `SelectionMultiRow` it adds or removes
the row and keeps the others; with `SelectionSingleRow` it selects the row, or
clears it if it was the selected one. With `SelectionMultiRow` the column's
header holds a select-all box. It selects every row, including rows a filter
hides and rows on other pages, or clears them all. `GridAPI.SelectAll`, by
contrast, selects only the rows shown.

`OnSelectionChanged` receives the selected rows as indexes into your data, not
screen positions, so they stay correct after the user sorts or filters.
`OnCellClicked`, `OnCellDoubleClicked` and `OnRowActivated` (Enter or Space on
a row) report clicks and activation. A tap on a row's checkbox is not reported
to `OnCellClicked`.

While `OnCellClicked` is set, the grid shows that its rows take taps. A press
shows across the whole row. On the desktop, the row under the mouse is tinted
and the cursor over it is a pointer. If only some cells do something, such as
a column of delete icons, set `GridOptions.HideTapFeedback` to turn this off.

[`ClickCell`](https://pkg.go.dev/github.com/belluikit/bellui/x/tables#DataGrid.ClickCell)
does from code what a click on a cell does: it selects the cell and runs
`OnCellClicked`. Without an `OnCellClicked`, or while the grid is disabled, it
does nothing. It takes the row's place on screen, which `DisplayRow` finds for a
row of your data:

{{< example file="extensions/tables/clicks/main.go" region="click" >}}

The arrow keys move the keyboard cursor, and the grid outlines the cursor's
cell while it has keyboard focus. Tab moves to the next cell and Shift+Tab to
the previous one, wrapping from row to row, as in a spreadsheet. To leave the
grid from the keyboard, press Ctrl+Tab, or Escape and then Tab. The copy
shortcut copies whole rows as
tab-separated text, every column of each selected row, or of the selected
cell's row. With multi-cell selection it copies only the selected cells, one
line for each row that has any. The paste shortcut puts the clipboard text into
the current cell, if that cell is editable.

## Editing

Make a column editable with `Editable`. It is a `*bool`, so a column without
it inherits from `DefaultColDef`. The user starts editing with a double-click
or F2, commits with Enter, and cancels with Escape. A click anywhere else,
on another cell, the header or outside the grid, also ends the edit and keeps
what was typed. Switching to another app leaves the edit open.

{{< example file="extensions/tables/editing/main.go" region="editing" >}}

The default editor is a text field, whatever the column type. Choose another
with `Editor`: `cell.NewSelectEditor` for a fixed list of choices,
`cell.NewCheckboxEditor` for booleans, `cell.NewDateEditor` for dates, or your
own [`cell.EditorFactory`](https://pkg.go.dev/github.com/belluikit/bellui/x/tables/cell#EditorFactory).
`CanEdit` refuses editing for individual rows of an editable column.

The built-in text and date editors are a
[`cell.Entry`](https://pkg.go.dev/github.com/belluikit/bellui/x/tables/cell#Entry),
a `widget.Entry` that reports losing focus. That is how the grid knows the
user clicked away. If your own editor factory returns a text field, return a
`cell.Entry` from `cell.NewEntry` to get the same behaviour. A plain
`widget.Entry` ends its edit only on Enter, Escape or a click inside the grid.

The undo and redo shortcuts undo and redo edits and pastes; `grid.Undo` and
`grid.Redo` do the same from code.

{{< callout type="warning" >}}
The grid writes an edited value back only when the row is a
`map[string]any`; it stores it under the column's `Field`. For struct rows,
copy the value into your data in `OnCellValueChanged`. The text editor
produces a `string`, even in a number column, so convert it there if you need
a number.
{{< /callout >}}

## Columns

{{< example file="extensions/tables/columns/main.go" region="columns" >}}

- **Pinned columns** stay in place while the rest scroll sideways. `Pinned:
  tables.PinLeft` or `tables.PinRight` sets this up; the header menu lets the
  user change it.
- **Column groups** put a shared header over several columns. A `ColumnDef`
  with `Children` is a group, and its `ColID` names it.
- **Hidden columns** are defined but not shown until you make them visible.
- A **blank header** suits a column whose cells say what it is, such as a
  column of icons. `HideHeaderText` leaves out only the painted text: the
  column keeps its `HeaderName` for screen readers, export, the filter popup
  and group totals, and its header still sorts and resizes.
- Users **resize** a column by dragging the edge of its header, and **move** it
  by dragging the header. `MinWidth` and `MaxWidth` bound resizing;
  `Resizable` and `Movable` turn each off. A column that scrolls can be dragged
  wider than the grid, which then scrolls sideways.
- **Tooltips**: `TooltipGetter` returns a cell's tooltip text from its row.
  A cell whose text is cut off shows its full text as a tooltip without one.
  The tooltip appears when the pointer rests on the cell, and takes neither
  the keyboard focus nor clicks.

The same changes can be made from code:

{{< example file="extensions/tables/columns/main.go" region="columnapi" >}}

### Column widths

A column with `Flex` takes a share of the width the other columns leave, by
its factor, within its `MinWidth` and `MaxWidth`. It follows the window as it
resizes, so a grid can have fixed columns and one that fills the rest. When
even the minimum widths don't fit, the grid scrolls sideways. Pinned columns
don't flex. A flex column the user resizes, or that you size with
`SetColumnWidth`, keeps that width.

The grid leaves a gap as wide as the vertical scroll bar after its last
column, so the bar never covers it. A flex column and `SizeColumnsToFit` fill
the width up to that gap. The gap is there whether or not the rows overflow,
so the columns do not move sideways when the list grows longer than the grid.

If you change `ColumnDefs` after the grid is built, call `ResolveColumns`. A
column whose def now asks for a different width gets it. A width the user
dragged the column to is kept, and so is a width restored by `SetGridState`
that differs from the def's. The columns also keep the order the user moved
them to, unless `ColumnDefs` lists them in a new order: then the new order
wins.

`GetGridState` returns the column widths, order, pinning and visibility, the
sort and the page, as a JSON-tagged struct. Save it and pass it to
`SetGridState` the next time the grid opens to restore all of them. A column
the saved state does not name keeps its place among the others, and a saved
page past the last shows the last.

## Grouping, pivots and tree data

**Row grouping** collects rows with the same value in one column under a group
row that the user expands and collapses:

{{< example file="extensions/tables/grouping/main.go" region="group" >}}

A tap on a group row, or Enter or Space on it, opens or closes the group. The
tap is not reported to `OnCellClicked`.
`ExpandAllGroups` and `CollapseAllGroups` open and close every group; pass
`""` to `SetRowGroupColumn` to remove the grouping.

A column with an `AggFunc` shows its aggregate on each group row, in its own
column: `pipeline.AggSum`, `AggAvg`, `AggMin`, `AggMax`, `AggCount`,
`AggFirst` or `AggLast`. Wrap it with `bellui.Ptr`, as above. A collapsed
group still counts all of its rows, and a screen reader hears the aggregates
as part of the group row's label.

- Values are read as numbers of any Go integer or float type. Anything else,
  `nil` and `""` included, is blank and skipped. `AggCount` counts every row,
  blank ones included.
- When every cell in a group is blank, the average, minimum, maximum, first
  and last are left empty, and the sum shows 0.
- The aggregate is a `float64`. It is shown through the column's
  `ValueFormatter`, which must then accept a `float64`. Without one, a column
  drawn by a `cell.NumberRenderer` uses its `Format`, and any other column
  rounds to two decimals. A count is always a whole number.

A **pivot** turns the values of one column into columns of their own and
aggregates a third column into the cells, with `pipeline.AggSum`, `AggAvg`,
`AggMin`, `AggMax`, `AggCount`, `AggFirst` or `AggLast`:

{{< example file="extensions/tables/grouping/main.go" region="pivot" >}}

**Tree data** shows rows as a hierarchy, indented under their parents, with a
disclosure arrow on each parent row. You supply two functions: one returns a
row's ID, the other its parent's ID, or a negative number for a top-level row.

{{< example file="extensions/tables/grouping/main.go" region="tree" >}}

The parent function returns an `int`, and it is looked up among the values the
ID function returns. An ID of any Go integer type matches it, such as an
`int64` database key; a string ID never does. A row whose parent is not found
is shown at the top level, and so is the first row of a loop of rows that
are each other's parents.

**Pagination** splits the rows into pages: `EnablePagination(50)`, then
`SetPage` and `GetPageCount` to move between them.

## Loading rows in pages

`OnVisibleRowsChanged` reports the first and last display rows in view
whenever scrolling, a resize or new data changes them. An empty grid reports
0, -1. To load data a page at a time, compare `last` with `RowCount` and
fetch the next page as the user nears the end:

{{< example file="extensions/tables/paging/main.go" region="paging" >}}

The callback can run while the grid lays itself out, so fetch on another
goroutine and add the rows back on the UI thread with `bellui.Do`.

## Master-detail rows

A master row expands to show a band beneath it with any widget you like:

{{< example file="extensions/tables/detail/main.go" region="detail" >}}

Master-detail needs `Enabled`, a `DetailRenderer` and a `DetailHeight` above
zero. The user expands a row with the arrow at the start of its first column.
Expansion follows the row, not its position, so it survives sorting and
filtering.

## Moving rows

Set `Options.RowDragEnabled` to let the user move rows, and `OnRowMoved` to
move them in your data:

{{< example file="extensions/tables/reorder/main.go" region="reorder" >}}

`OnRowMoved` receives source rows, indexes into your data. Take the row out at
`from` and insert it at `to`, so that it ends up where the row at `to` was.
The grid moves its own state the same way: the selection, the keyboard cursor
and expanded detail rows stay on their rows. `MoveRow` moves a row from code,
with display rows, and calls `OnRowMoved` too.

The user moves a row in four ways:

- **With a mouse**, by dragging the row. If a column has `RowDragHandle` set,
  its cells draw a grip, and the mouse moves rows only from the grip. While
  the row is dragged, a copy of it follows the pointer and the other rows make
  room where it will land. Near the top or bottom edge, the grid scrolls,
  faster closer to the edge. Escape puts the row back.
- **By touch, with a grip**: dragging a grip moves its row at once.
- **By touch, anywhere on the row**: hold the row still, then drag it up or
  down. A swipe without the hold scrolls the grid.
- **From the keyboard**: Alt+Up and Alt+Down (Option on a Mac) move the row
  under the keyboard cursor one place, and the cursor stays on it. Screen
  readers offer "Move up" and "Move down" on each row.

While a sort, a row grouping, a pivot or tree data puts the rows in order,
the user cannot move them, since a moved row would jump straight back. The
grips are drawn grey. Touching or clicking a grey grip shows a short message
with the reason and the way out, such as "Clear the sort to reorder rows",
and screen readers announce it. A filter or pagination does not stop rows
from moving.

## Row actions

A row can slide sideways under a finger to uncover buttons, as the rows of a
mail app uncover Archive or Delete. `LeadingSwipeActions` and
`TrailingSwipeActions` return a row's buttons, given its source row:

{{< example file="extensions/tables/swipe/main.go" region="swipe" >}}

Each
[`RowSwipeAction`](https://pkg.go.dev/github.com/belluikit/bellui/x/tables#RowSwipeAction)
has a `Label`, an optional `Icon`, an `Importance` that colours the button,
and `OnTriggered`, which receives the source row. Leading actions sit at the
row's leading edge, the left or, in a right-to-left layout, the right. A swipe
away from that edge uncovers them. Trailing actions sit at the other edge.

- Released past half of its buttons, or flicked, a row stays open. Otherwise
  it slides back. A tap anywhere on the grid, a scroll or new data closes it.
- An action with `FullSwipe` also runs when the row is swiped most of the way
  across. Only the first action of a side can have it.
- In a grid wider than the screen, a sideways swipe scrolls the grid while it
  can. A swipe that starts with the grid already at that edge swipes the row.
- The whole row slides, pinned columns included. Group rows and detail bands
  don't swipe.
- A two-finger trackpad swipe works the same way on macOS, and on Linux under
  Wayland. Windows, X11 and browsers don't report when a trackpad gesture
  starts and ends, so there a trackpad only scrolls the grid. A mouse drag
  never swipes a row.

The same actions are reachable without a swipe. A screen reader offers them on
each of the row's cells. A secondary tap or the Menu key on a row lists them in
a menu, unless you show a context menu of your own with
`OnCellSecondaryTapped` or `OnCellContextMenu`. If you do,
`RowSwipeMenuItems(sourceRow)` returns them as menu items to add to yours.

## Sparklines

The [`sparkline`](https://pkg.go.dev/github.com/belluikit/bellui/x/tables/sparkline)
package draws a small chart in each cell of a column whose values are
`[]float64`. There are four kinds: `Line`, `Area`, `Bar` and `Column`.

{{< example file="extensions/tables/sparklines/main.go" region="sparklines" >}}

The same charts are available outside a grid as widgets, with
`sparkline.NewLine` and the other constructors. Hovering such a widget
highlights the nearest point and shows its value.

## Export

The API exports the rows the grid currently shows, after filtering and
sorting, with formatted values:

{{< example file="extensions/tables/export/main.go" region="export" >}}

| Method | Writes |
| --- | --- |
| `ExportCSV` | Comma-separated values with a header row |
| `ExportTSV` | Tab-separated values |
| `ExportExcel` | An `.xlsx` workbook |
| `ExportPDF` | A paginated report: headers repeated on every page, columns scaled to fit, page numbers, an optional title. `PDFOptions` sets the paper size, orientation, font size and a row limit. |
| `ExportPXF` | A PXF file that carries its own schema, with the rows in a `@dataset`. See [PXF: rows with their schema](#pxf-rows-with-their-schema). |

Each writes to an `io.Writer`, so you choose where the file goes.

`ExportCSV` and `ExportTSV` put a `'` before a text cell that starts with `=`,
`+`, `-`, `@`, a tab or a carriage return. A spreadsheet app then shows the
cell as text instead of running it as a formula. Numbers are written as they
are.

For a file that another program reads, you may want those cells unchanged. The
[`export`](https://pkg.go.dev/github.com/belluikit/bellui/x/tables/export)
package's `CSVWithOptions` and `TSVWithOptions` take a `KeepFormulas` option.
They need the columns and the rows from you. A small type passes on the rows
the grid shows:

{{< example file="extensions/tables/export/main.go" region="rows" >}}

{{< example file="extensions/tables/export/main.go" region="raw" >}}

A column's `Field` is looked up only in rows that are a `map[string]any`. For
struct rows, set its `ValueGetter`. Don't set `KeepFormulas` for a file that
someone may open in a spreadsheet app: a cell typed by a stranger could then run
as a formula.

### PXF: rows with their schema

A CSV file holds only text, so whoever opens it has to guess which columns are
numbers or dates. [PXF](https://protowire.org) is a text format for Protocol
Buffer messages, and a PXF file can carry the description of its own data.
`ExportPXF` writes both parts:

- `@proto` holds the schema: a message type with one field per column.
- `@dataset` holds the rows, as typed values in the order of those columns.

Tell the grid what type each number column has, with `ExportType`:

{{< example file="extensions/tables/pxfsave/main.go" region="grid" >}}

Then export, with a name for the row's message type:

{{< example file="extensions/tables/pxfsave/main.go" region="save" >}}

This is the whole file it writes:

{{< example file="extensions/tables/pxfsave/trades.pxf" lang="text" >}}

- The price is `12.5`, not `$12.50`: a column with an `ExportType` exports its
  value and ignores its `ValueFormatter`. Without an `ExportType`, a column with
  a formatter exports the formatted text.
- Text, boolean and date columns need no `ExportType`. Date values must be a
  `time.Time`.
- The grid never guesses a type or converts a value. A number column without an
  `ExportType` or a `ValueFormatter`, or a value of another type, makes the
  export return an error.
- A `nil` value becomes an empty cell, as in the last row.
- Each `Field` becomes a field name, so it must be made of letters, digits and
  underscores, and not start with a digit.
- Fields are numbered in the order the columns are shown, and a hidden column is
  left out. If the user moves or hides columns, the schema in the next file
  differs too, so read each file with the schema it carries.

#### Open the file again

The reader needs nothing but the file. This program shows any file written this
way, and knows nothing about trades. It uses the PXF parser and a Protocol
Buffer compiler, both in Go:

```sh
go get github.com/trendvidia/protowire-go github.com/trendvidia/protocompile
```

First, compile the schema inside the file:

{{< example file="extensions/tables/pxfopen/main.go" region="schema" >}}

Then read each row into a message of that type, and make a grid with one column
per field:

{{< example file="extensions/tables/pxfopen/main.go" region="open" >}}

The field's type decides how its column draws, sorts and filters:

{{< example file="extensions/tables/pxfopen/main.go" region="column" >}}

An empty cell in a text, number or boolean column reads back as `""`, `0` or
`false`. Only a date can be told apart from an empty cell, with `Has`.

## Touch screens

A swipe that starts on the grid scrolls the grid if its body can still move
that way. Otherwise it scrolls the page around the grid. A swipe on the
header always scrolls the page.

A finger held still on a row tints it, and what the finger does next decides
the rest:

- A sideways drag swipes the row to its [actions](#row-actions).
- A drag up or down moves the row where rows can be
  [moved](#moving-rows), and scrolls the grid where they can't.
- Lifting the finger without moving opens the context menu.

A hold that has none of these to do, on a cell whose text is cut off, shows
the cell's full text.

## Right to left

In a right-to-left layout the grid is mirrored. The first column is at the
right, `PinLeft` columns are at the right edge and `PinRight` columns at the
left. A grid wider than its window opens showing its first column. Taps,
column resizing and moving, the arrow keys, the checkbox column, group rows,
detail rows, the editor and swiped rows all follow the mirrored layout.

## Disabling the grid

`DataGrid` has `Disable`, `Enable` and `Disabled`, like other widgets. A
disabled grid keeps its place and its rows, and draws its text in the
disabled colours. It takes no input: no tap, drag, scroll, key or shortcut,
and Tab skips it. It neither selects, sorts, filters, resizes, reorders nor
edits. An open editor closes without saving its value. Cells drawn by a
column's `CellRenderer`, and master-detail content, are your own widgets.
The grid does not disable them, but they are drawn dimmed and take no tap, as
everything inside a [disabled widget](/docs/widgets/#disabled-widgets) is.
You can call `Disable` before the grid is shown.

## Licence

`x/tables` is BSD 3-Clause licensed, like Bellui. Its feature set is
modelled on that of [AG Grid](https://www.ag-grid.com/), a JavaScript data
grid.
