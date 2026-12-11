// Two charts on a scrolling page, each with a minimum height.
package main

import (
	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/geo"

	"github.com/belluikit/bellui/x/charts/axis"
	"github.com/belluikit/bellui/x/charts/chart"
	"github.com/belluikit/bellui/x/charts/series"
)

func barChart(title string, data []float64) *chart.Chart {
	return chart.New(chart.Option{
		Title:  &chart.Title{Text: title},
		XAxis:  []axis.Config{{Type: axis.TypeCategory, Data: []string{"Q1", "Q2", "Q3", "Q4"}}},
		YAxis:  []axis.Config{{Type: axis.TypeValue}},
		Series: []series.Series{&series.BarSeries{SeriesName: title, Data: data}},
	})
}

func main() {
	a := app.New()
	w := a.NewWindow("Report")
	w.Resize(geo.NewSize(600, 480))

	//docs:start minsize
	sales := barChart("Sales", []float64{120, 180, 150, 210})
	costs := barChart("Costs", []float64{90, 110, 105, 130})
	sales.SetMinSize(geo.NewSize(0, 320)) // 0 keeps the default width, 200
	costs.SetMinSize(geo.NewSize(0, 320))

	page := container.NewVScroll(container.NewVBox(sales, costs))
	//docs:end minsize

	w.SetContent(page)
	bellui.ShowAndRun(w)
}
