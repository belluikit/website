// Save a grid as a PXF file that carries its own schema.
package main

import (
	"bytes"
	"fmt"
	"os"
	"time"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/dialog"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/widget"

	"github.com/belluikit/bellui/x/tables"
	"github.com/belluikit/bellui/x/tables/export"
)

//docs:start grid
func newGrid(trades []map[string]any) *tables.DataGrid {
	return tables.NewDataGrid(
		[]*tables.ColumnDef{
			{Field: "symbol", HeaderName: "Symbol", Width: 100},
			{
				Field: "price", HeaderName: "Price", Type: tables.ColumnNumber, Width: 100,
				ValueFormatter: func(v any) string { return fmt.Sprintf("$%.2f", v) },
				ExportType:     export.FieldDouble,
			},
			{
				Field: "qty", HeaderName: "Quantity", Type: tables.ColumnNumber, Width: 100,
				ExportType: export.FieldInt64,
			},
			{Field: "open", HeaderName: "Open", Type: tables.ColumnBoolean, Width: 80},
			{Field: "at", HeaderName: "Traded at", Type: tables.ColumnDate, Flex: 1},
		},
		func() int { return len(trades) },
		func(row int) any { return trades[row] },
	)
}

//docs:end grid

func main() {
	a := app.New()
	w := a.NewWindow("Save as PXF")
	w.Resize(geo.NewSize(560, 320))

	day := time.Date(2026, 12, 11, 9, 30, 0, 0, time.UTC)
	grid := newGrid([]map[string]any{
		{"symbol": "ACME", "price": 12.5, "qty": 10, "open": true, "at": day},
		{"symbol": "GLOBEX", "price": 99.0, "qty": 3, "open": false, "at": day.Add(15 * time.Minute)},
		{"symbol": "INITECH", "price": 7.25, "qty": 120, "open": true, "at": nil}, // not traded yet
	})

	//docs:start save
	save := func() error {
		var buf bytes.Buffer
		if err := grid.API().ExportPXF(&buf, "trades.v1.Trade"); err != nil {
			return err
		}
		return os.WriteFile("trades.pxf", buf.Bytes(), 0o644)
	}
	//docs:end save

	button := widget.NewButton("Save trades.pxf", func() {
		if err := save(); err != nil {
			dialog.ShowError(err, w)
		}
	})
	w.SetContent(container.NewBorder(button, nil, nil, nil, grid))
	bellui.ShowAndRun(w)
}
