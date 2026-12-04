// Colouring by value: a VisualMap colours each bar by its value.
package main

import (
	"image/color"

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
	w := a.NewWindow("Visual map")
	w.Resize(geo.NewSize(900, 560))

	//docs:start visualmap
	c := chart.New(chart.Option{
		Title: &chart.Title{Text: "Errors by service", SubText: "Darker bars have more errors"},
		XAxis: []axis.Config{{Type: axis.TypeCategory, Data: []string{"auth", "search", "billing", "media", "mail"}}},
		YAxis: []axis.Config{{Type: axis.TypeValue}},
		Series: []series.Series{
			&series.BarSeries{SeriesName: "Errors", Data: []float64{4, 12, 38, 21, 8}, CornerRadius: 4},
		},
		VisualMap: []component.VisualMapConfig{{
			Min: 0, Max: 40,
			InRange: component.VisualMapRange{Colors: []color.Color{
				color.NRGBA{R: 255, G: 224, B: 178, A: 255}, // at Min
				color.NRGBA{R: 230, G: 81, B: 0, A: 255},    // at Max
			}},
			SeriesIndex: -1, // every series; 0, the zero value, is only the first
		}},
	})
	//docs:end visualmap

	w.SetContent(c)
	bellui.ShowAndRun(w)
}
