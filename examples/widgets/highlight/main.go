// Colour parts of an Entry's text, and let each quotation read in its own
// direction.
package main

import (
	"strings"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/theme"
	"github.com/belluikit/bellui/widget"
)

//docs:start highlight
// quotations colours the text between double quotes.
func quotations(line string, state int) ([]widget.StyleRun, int) {
	var runs []widget.StyleRun
	for i, part := range strings.Split(line, `"`) {
		if i > 0 {
			runs = append(runs, widget.StyleRun{Text: `"`})
		}
		run := widget.StyleRun{Text: part}
		if i%2 == 1 { // between two quotes
			run.ColorName = theme.ColorNamePrimary
			run.Direction = bellui.TextDirectionFirstStrong
		}
		runs = append(runs, run)
	}
	return runs, 0 // no quotation continues on the next line
}

//docs:end highlight

func main() {
	a := app.New()
	w := a.NewWindow("Quotations")
	w.Resize(geo.NewSize(460, 200))

	//docs:start entry
	notes := widget.NewMultiLineEntry()
	notes.LineHighlighter = quotations
	notes.SuppressGutter = true // no line numbers
	notes.SetText("She said \"good morning!\" to everyone.\n" +
		"He answered \"صباح الخير!\" and sat down.")
	//docs:end entry

	w.SetContent(notes)
	bellui.ShowAndRun(w)
}
