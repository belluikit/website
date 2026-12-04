// Bar series side by side in each category, with patterns over the bars.
package main

import (
	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/geo"

	"github.com/belluikit/bellui/x/charts/axis"
	"github.com/belluikit/bellui/x/charts/chart"
	"github.com/belluikit/bellui/x/charts/component"
	"github.com/belluikit/bellui/x/charts/series"
)

func main() {
	a := app.New()
	w := a.NewWindow("Grouped bars")
	w.Resize(geo.NewSize(640, 420))

	//docs:start grouped
	c := chart.New(chart.Option{
		Title: &chart.Title{Text: "Support tickets", SubText: "Per weekday"},
		XAxis: []axis.Config{{Type: axis.TypeCategory, Data: []string{"Mon", "Tue", "Wed", "Thu", "Fri"}}},
		YAxis: []axis.Config{{Type: axis.TypeValue}},
		Series: []series.Series{
			// No Stack, so the two series stand side by side.
			&series.BarSeries{SeriesName: "Opened", Data: []float64{42, 38, 51, 47, 35}},
			&series.BarSeries{
				SeriesName: "Closed",
				Data:       []float64{39, 41, 44, 50, 40},
				BarGap:     0.2, // a fifth of a bar's width between the bars
			},
		},
		// A pattern per series, so the bars can be told apart without colour.
		Decal: &component.DecalConfig{
			Enabled:  true,
			Patterns: []component.DecalPattern{component.DecalNone, component.DecalStripe},
		},
	})
	//docs:end grouped

	w.SetContent(c)
	bellui.ShowAndRun(w)
}
