// A timeline: step or play through one chart per year.
package main

import (
	"time"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/geo"

	"github.com/belluikit/bellui/x/charts/axis"
	"github.com/belluikit/bellui/x/charts/chart"
	"github.com/belluikit/bellui/x/charts/component"
	"github.com/belluikit/bellui/x/charts/series"
)

var (
	years    = []string{"2021", "2022", "2023", "2024", "2025"}
	browsers = []string{"Chrome", "Safari", "Edge", "Firefox", "Other"}
	share    = [][]float64{
		{64, 19, 4, 4, 9},
		{65, 19, 4, 3, 9},
		{63, 20, 5, 3, 9},
		{65, 18, 5, 3, 9},
		{67, 17, 5, 2, 9},
	}
)

// optionFor builds the chart for one step of the timeline.
func optionFor(i int) chart.Option {
	zero, hundred := 0.0, 100.0
	return chart.Option{
		Title:     &chart.Title{Text: "Browser share, " + years[i], SubText: "Percent of page views"},
		Animation: true, // SetOption morphs from the previous year
		Grid:      &chart.Grid{Left: 56, Right: 20, Top: 12, Bottom: 30},
		XAxis:     []axis.Config{{Type: axis.TypeCategory, Data: browsers}},
		YAxis:     []axis.Config{{Type: axis.TypeValue, Min: &zero, Max: &hundred}},
		Series:    []series.Series{&series.BarSeries{SeriesName: "Share", Data: share[i], CornerRadius: 4}},
	}
}

func main() {
	a := app.New()
	w := a.NewWindow("Timeline")
	w.Resize(geo.NewSize(900, 560))

	c := chart.New(optionFor(0))

	//docs:start timeline
	tl := component.NewTimelineState(len(years),
		component.TimelineConfig{
			Interval: 1500 * time.Millisecond,
			Loop:     true,
			AutoPlay: true, // play as soon as the controls are shown
		},
		func(i int) {
			// Every step runs on the UI thread, during playback too.
			c.SetOption(optionFor(i))
		})

	// Back, play or pause, forward, a slider, and the year of the step.
	controls := component.NewTimelineControls(tl, years...)
	//docs:end timeline

	w.SetContent(container.NewBorder(nil, controls, nil, nil, c))
	bellui.ShowAndRun(w)
}
