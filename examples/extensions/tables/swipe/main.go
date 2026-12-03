// Rows that slide sideways to show buttons, as a mail app's rows do.
package main

import (
	"fmt"
	"slices"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/theme"
	"github.com/belluikit/bellui/widget"

	"github.com/belluikit/bellui/x/tables"
)

type Message struct {
	From    string
	Subject string
}

func main() {
	a := app.New()
	w := a.NewWindow("Swipe")
	w.Resize(geo.NewSize(500, 400))

	var inbox []Message
	for i := range 30 {
		inbox = append(inbox, Message{From: fmt.Sprintf("Sender %d", i+1), Subject: fmt.Sprintf("Subject %d", i+1)})
	}
	status := widget.NewLabel("")

	grid := tables.NewDataGrid(
		[]*tables.ColumnDef{
			{Field: "From", Width: 140},
			{Field: "Subject", Flex: 1},
		},
		func() int { return len(inbox) },
		func(row int) any { return inbox[row] },
	)

	//docs:start swipe
	remove := func(row int) {
		inbox = slices.Delete(inbox, row, row+1)
		grid.RefreshData()
	}
	// Swiping away from the leading edge (the left, or the right in a
	// right-to-left layout) uncovers these.
	grid.LeadingSwipeActions = func(row int) []tables.RowSwipeAction {
		return []tables.RowSwipeAction{{
			Label:       "Reply",
			Icon:        theme.MailReplyIcon(),
			Importance:  widget.HighImportance,
			OnTriggered: func(row int) { status.SetText("Reply to " + inbox[row].From) },
		}}
	}
	// The first action of a side is the outermost. Only it can have FullSwipe,
	// which runs it when the row is swiped most of the way across.
	grid.TrailingSwipeActions = func(row int) []tables.RowSwipeAction {
		return []tables.RowSwipeAction{
			{Label: "Delete", Icon: theme.DeleteIcon(), Importance: widget.DangerImportance, FullSwipe: true, OnTriggered: remove},
			{Label: "Mark read", OnTriggered: func(row int) { status.SetText("Read: " + inbox[row].Subject) }},
		}
	}
	//docs:end swipe

	w.SetContent(container.NewBorder(nil, status, nil, nil, grid))
	bellui.ShowAndRun(w)
}
