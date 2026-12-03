// Rows the user reorders: by the grip column, by holding a row on a touch
// screen, or with Alt+Up and Alt+Down.
package main

import (
	"fmt"
	"slices"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/geo"

	"github.com/belluikit/bellui/x/tables"
)

type Task struct {
	Title string
	Owner string
}

func main() {
	a := app.New()
	w := a.NewWindow("Reorder")
	w.Resize(geo.NewSize(500, 400))

	var tasks []Task
	for i := range 30 {
		tasks = append(tasks, Task{Title: fmt.Sprintf("Task %d", i+1), Owner: []string{"Ana", "Rui", "Inês"}[i%3]})
	}

	//docs:start reorder
	grid := tables.NewDataGrid(
		[]*tables.ColumnDef{
			// The grip column shows no value, so it needs no Field.
			{ColID: "grip", HeaderName: "Move", HideHeaderText: true, RowDragHandle: true, Width: 40},
			{Field: "Title", Flex: 1},
			{Field: "Owner", Width: 120},
		},
		func() int { return len(tasks) },
		func(row int) any { return tasks[row] },
	)
	grid.Options.RowDragEnabled = true
	// The grid does not reorder your data. Move the row in OnRowMoved: take it
	// out at from and put it in at to.
	grid.OnRowMoved = func(from, to int) {
		t := tasks[from]
		tasks = slices.Delete(tasks, from, from+1)
		tasks = slices.Insert(tasks, to, t)
	}
	//docs:end reorder

	w.SetContent(grid)
	bellui.ShowAndRun(w)
}
