// Horizontal bars: the categories on the Y axis, the values on the X axis.
package main

import (
	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/geo"

	"github.com/belluikit/bellui/x/charts/axis"
	"github.com/belluikit/bellui/x/charts/chart"
	"github.com/belluikit/bellui/x/charts/series"
)

func main() {
	a := app.New()
	w := a.NewWindow("Horizontal bars")
	w.Resize(geo.NewSize(640, 420))

	//docs:start hbar
	c := chart.New(chart.Option{
		Title: &chart.Title{Text: "Downloads by platform", SubText: "Thousands, last month"},
		Grid:  &chart.Grid{Left: 80, Right: 20, Top: 40, Bottom: 40},
		// A value X axis and a category Y axis: the bars lie along the X axis.
		XAxis: []axis.Config{{Type: axis.TypeValue}},
		YAxis: []axis.Config{{
			Type: axis.TypeCategory,
			// The first category is at the bottom.
			Data: []string{"Linux", "Windows", "macOS", "Android", "iOS"},
		}},
		Series: []series.Series{
			// One value per category of the Y axis.
			&series.BarSeries{SeriesName: "Downloads", Data: []float64{12, 31, 24, 45, 38}, CornerRadius: 4},
		},
	})
	//docs:end hbar

	w.SetContent(c)
	bellui.ShowAndRun(w)
}
