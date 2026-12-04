---
title: Line, area, bar, scatter and pie
description: The everyday chart types in x/charts, with their main fields, examples and screenshots.
weight: 1
---

These are the series most charts are made of. Line, bar and scatter series
are drawn on the chart's axes and can be mixed in one chart. A pie needs no
axes. Bars can also lie along the X axis, with the categories on the Y axis:
see [Horizontal bars](#horizontal-bars). Every example on this page is a
complete program; the parts shown are the `Option` passed to `chart.New`.

## Line

A [`LineSeries`](https://pkg.go.dev/github.com/belluikit/bellui/x/charts/series#LineSeries)
joins one value per category with straight segments. Use it for values that
change over an ordered axis, such as time.

{{< screenshot name="charts-line" alt="A line chart with three series: a solid line with circle markers, a dashed target line, and a stepped line with a gap in April" >}}

{{< example file="extensions/charts/series/line/main.go" region="line" >}}

The main fields:

- `Data` holds one value per category. `math.NaN()` marks a missing value: the
  line breaks there. With `ConnectNulls` set, the gap is bridged with a dashed
  segment instead. A series whose values are all missing, or that has none
  yet, draws nothing and leaves the axes to the other series.
- `Symbol` and `SymbolSize` put a marker on each point (default size 6):
  `SymbolCircle`, `SymbolRect` (a square), `SymbolTriangle` (pointing up) or
  `SymbolDiamond`. Markers are drawn only while the line has 200 points or
  fewer.
- `Smooth` draws a curve through the points instead of straight segments.
- `Step` draws a staircase instead of slopes: `StepStart`, `StepMiddle` or
  `StepEnd` says where in each interval the line jumps. When both are set,
  `Step` wins over `Smooth`.
- `LineStyle` sets `Color`, `Width` (default 2) and `Dash`, a pattern of dash
  and gap lengths in pixels: `{6, 4}` draws 6 px dashes with 4 px gaps.
- `Stack` stacks the line on top of other series with the same stack name.
- `YAxisIndex` picks the Y axis when the chart has several.

A line with more points than the plot is pixels wide is downsampled before it
is drawn, with the LTTB algorithm, which keeps the shape of the curve.
`AppendValues`, or `AppendData` on the chart, adds points without rebuilding
the option (see [Live data](../#live-data)).

## Area

An area chart is a line series with an
[`AreaStyle`](https://pkg.go.dev/github.com/belluikit/bellui/x/charts/series#AreaStyle).
The fill shows volume under the line, such as load or traffic over a day.

{{< screenshot name="charts-area" alt="An area chart of CPU load over 24 hours, filled under the line" >}}

{{< example file="extensions/charts/series/area/main.go" region="area" >}}

The fill follows the line, curves and steps included, down to zero on the Y
axis. A line with a `Stack` is filled down to the series it is stacked on,
so stacked areas sit on top of each other. Where the line has a gap, the fill
has one too.

`AreaStyle.Opacity` sets how transparent the fill is (default 0.3), and
`AreaStyle.Color` overrides the line's colour for the fill.

## Bar

A [`BarSeries`](https://pkg.go.dev/github.com/belluikit/bellui/x/charts/series#BarSeries)
draws one bar per category. Use it to compare amounts between categories.

{{< screenshot name="charts-bar" alt="A bar chart of quarterly profit with one negative quarter, and an average line drawn over the bars" >}}

{{< example file="extensions/charts/series/bar/main.go" region="bar" >}}

The main fields:

- `Data` holds one value per category. Negative values grow down from zero.
- `BarWidth` is the bar's width as a fraction of the space per category. Left
  at 0, the bar series side by side in a category share 0.6 of its width.
- `CornerRadius` rounds the corners. `BorderColor` and `BorderWidth` add an
  outline. `Color` overrides the palette colour.
- `Stack` stacks bars with the same stack name, as in the
  [stacked example](../#series-types).

`AppendValues` adds bars in place, like the line series.

### Bars side by side

Bar series without a shared `Stack` stand side by side in each category, in
the order of `Option.Series`. A stack takes one place, as a single bar does.
The bars keep their width when one series has fewer values than another.

{{< example file="extensions/charts/series/groupedbar/main.go" region="grouped" >}}

{{< screenshot name="charts-groupedbar" alt="Two bar series side by side for each weekday, opened tickets in solid blue and closed tickets with a striped pattern" >}}

- `BarGap` is the space between the bars of a category, as a fraction of a
  bar's width. 0 puts them edge to edge. A negative gap makes them overlap,
  and `BarGap: -1` draws them on top of each other, each centred on the
  category. The last bar series that sets a gap sets it for the whole chart.
- Bars that together would be wider than their category are narrowed to fit
  it.
- A series the user hides in the legend leaves its place to the others.

`Option.Decal` draws a pattern over the bars of each series, and over its
swatch in the legend, so that readers who cannot tell the colours apart can
still tell the series apart. `Patterns` has one
[`DecalPattern`](https://pkg.go.dev/github.com/belluikit/bellui/x/charts/component#DecalPattern)
per series, in order, and starts over when there are more series. Pie slices
take a pattern each in the same way.

### Horizontal bars

With a category Y axis and a value X axis, a bar series lies along the X axis:
one bar per category of the Y axis, centred on its label. The first category
is at the bottom.

{{< example file="extensions/charts/series/hbar/main.go" region="hbar" >}}

{{< screenshot name="charts-hbar" alt="Horizontal bars of downloads by platform, one bar per platform along the value axis, Linux at the bottom and iOS at the top" >}}

Everything else works as for upright bars: stacks, bars side by side, `Inverse`
axes, zoom, tooltips and the entrance animation. Line, pictorial, box plot and
candlestick series on the same axes lie along the X axis too, so you can mix
them. Scatter points keep their own X and Y.

In a hit, such as the one a click handler or a tooltip formatter receives, `X`
is still the category and `Y` the value. The axis tooltip
(`TooltipTriggerAxis`) lists the series in the row under the pointer. The
builder adds a category Y axis with `CategoryY`.

## Scatter

A [`ScatterSeries`](https://pkg.go.dev/github.com/belluikit/bellui/x/charts/series#ScatterSeries)
places a marker at each x, y pair. Use it to show how two measures relate.
Both axes are usually value axes.

{{< screenshot name="charts-scatter" alt="A scatter chart with two clusters of points, one drawn with circles and one with squares" >}}

{{< example file="extensions/charts/series/scatter/main.go" region="scatter" >}}

`Data` stores the pairs flat: `[x0, y0, x1, y1, ...]`. `Symbol` chooses the
marker shape, as for a line, `SymbolSize` its size (default 8), and `Color`
overrides the palette. `AppendValues` takes further pairs in the same flat form.

## Pie

A [`PieSeries`](https://pkg.go.dev/github.com/belluikit/bellui/x/charts/series#PieSeries)
shows how a whole divides into parts. It ignores the axes and is drawn in the
middle of the plot area.

{{< screenshot name="charts-pie" alt="A pie chart of storage by file type with five slices, small gaps between them, and a label next to each" >}}

{{< example file="extensions/charts/series/pie/main.go" region="pie" >}}

The main fields:

- `Data` is a list of
  [`PieDataItem`](https://pkg.go.dev/github.com/belluikit/bellui/x/charts/series#PieDataItem):
  a `Name`, a `Value` and an optional `Color` for that slice.
- `Radius` is a fraction of the available space (default 0.75).
- `InnerRadius` is a fraction of `Radius`. Any value above 0 cuts a hole in the
  middle and makes a doughnut.
- `StartAngle` is where the first slice starts, in degrees, with 0 at the top.
  Slices go clockwise.
- `PadAngle` leaves a gap of that many degrees between slices.
- `ShowLabels` writes each slice's name outside it, in the slice's colour.

Slices take their colours from a fixed built-in palette, not from
`Option.Color`. Set `PieDataItem.Color` to choose them.
