// A grid on a scrolling page, with a minimum size, whose rows play a song when
// clicked, and a button that clicks a row from code.
package main

import (
	"fmt"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/widget"

	"github.com/belluikit/bellui/x/tables"
)

func main() {
	a := app.New()
	w := a.NewWindow("Songs")
	w.Resize(geo.NewSize(480, 480))

	songs := make([]map[string]any, 40)
	for i := range songs {
		songs[i] = map[string]any{"title": fmt.Sprintf("Song %d", i+1), "minutes": 2 + i%4}
	}
	playing := widget.NewLabel("Nothing is playing")

	grid := tables.NewDataGrid(
		[]*tables.ColumnDef{
			{Field: "title", HeaderName: "Title", Flex: 1},
			{Field: "minutes", HeaderName: "Minutes", Type: tables.ColumnNumber, Width: 100},
		},
		func() int { return len(songs) },
		func(row int) any { return songs[row] },
	)

	//docs:start click
	grid.OnCellClicked = func(id tables.CellID) {
		// id.Row is the row on screen. SourceRow finds it in your data.
		song := songs[grid.SourceRow(id.Row)]
		playing.SetText(fmt.Sprintf("Playing %s", song["title"]))
	}
	first := widget.NewButton("Play the first song", func() {
		// DisplayRow is -1 when a filter or another page hides the row.
		if row := grid.DisplayRow(0); row >= 0 {
			grid.ClickCell(row, 0)
		}
	})
	//docs:end click

	//docs:start minsize
	// The header and seven rows, as wide as the page.
	grid.SetMinSize(geo.NewSize(0, 360))
	page := container.NewVScroll(container.NewVBox(first, playing, grid))
	//docs:end minsize

	w.SetContent(page)
	bellui.ShowAndRun(w)
}
