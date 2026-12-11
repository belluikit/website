// Show any PXF file that carries a schema and a dataset in a grid. Nothing here
// knows what the file holds: the columns and their types come from the file.
//
//	go run . trades.pxf
package main

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/widget"

	"github.com/belluikit/bellui/x/tables"
	"github.com/trendvidia/protocompile"
	"github.com/trendvidia/protowire-go/encoding/pxf"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

//docs:start schema
// rowType compiles the schema inside the file and returns its row type.
func rowType(doc *pxf.Document) (protoreflect.MessageDescriptor, error) {
	if len(doc.Protos) != 1 || doc.Protos[0].Shape != pxf.ProtoSource || len(doc.Datasets) != 1 {
		return nil, errors.New("want one @proto with its source, and one @dataset")
	}
	source := map[string]string{"schema.proto": string(doc.Protos[0].Body)}
	compiler := protocompile.Compiler{
		Resolver: protocompile.WithStandardImports(&protocompile.SourceResolver{
			Accessor: protocompile.SourceAccessorFromMap(source),
		}),
	}
	files, err := compiler.Compile(context.Background(), "schema.proto")
	if err != nil {
		return nil, err
	}
	name := protoreflect.FullName(doc.Datasets[0].Type)
	row, ok := files[0].FindDescriptorByName(name).(protoreflect.MessageDescriptor)
	if !ok {
		return nil, errors.New("the schema does not define " + string(name))
	}
	return row, nil
}

//docs:end schema

//docs:start open
// openPXF builds a grid from a file's contents.
func openPXF(data []byte) (*tables.DataGrid, error) {
	doc, err := pxf.Parse(data)
	if err != nil {
		return nil, err
	}
	desc, err := rowType(doc)
	if err != nil {
		return nil, err
	}

	// One message per row, checked against the schema as it is read.
	set := doc.Datasets[0]
	rows := make([]protoreflect.Message, len(set.Rows))
	for i, row := range set.Rows {
		msg := dynamicpb.NewMessage(desc)
		if err := pxf.BindRow(msg, set.Columns, row); err != nil {
			return nil, err
		}
		rows[i] = msg
	}

	// One column per field.
	var columns []*tables.ColumnDef
	for i := range desc.Fields().Len() {
		columns = append(columns, column(desc.Fields().Get(i)))
	}
	return tables.NewDataGrid(columns,
		func() int { return len(rows) },
		func(row int) any { return rows[row] },
	), nil
}

//docs:end open

//docs:start column
// column describes one field of the schema to the grid.
func column(field protoreflect.FieldDescriptor) *tables.ColumnDef {
	def := &tables.ColumnDef{
		Field: string(field.Name()),
		Width: 120,
		ValueGetter: func(row any) any {
			return row.(protoreflect.Message).Get(field).Interface()
		},
	}
	switch field.Kind() {
	case protoreflect.BoolKind:
		def.Type = tables.ColumnBoolean
	case protoreflect.Int64Kind, protoreflect.Uint64Kind, protoreflect.DoubleKind:
		def.Type = tables.ColumnNumber
	case protoreflect.MessageKind:
		if field.Message().FullName() == "google.protobuf.Timestamp" {
			def.Type, def.Width = tables.ColumnDate, 160
			def.ValueGetter = func(row any) any { return timestamp(row.(protoreflect.Message), field) }
			def.ValueFormatter = func(v any) string {
				at, ok := v.(time.Time)
				if !ok {
					return ""
				}
				return at.Format("2006-01-02 15:04")
			}
		}
	}
	return def
}

// timestamp returns a Timestamp field as a time.Time, or nil for an empty cell.
func timestamp(row protoreflect.Message, field protoreflect.FieldDescriptor) any {
	if !row.Has(field) {
		return nil
	}
	ts, parts := row.Get(field).Message(), field.Message().Fields()
	return time.Unix(ts.Get(parts.ByName("seconds")).Int(), ts.Get(parts.ByName("nanos")).Int()).UTC()
}

//docs:end column

func main() {
	a := app.New()
	w := a.NewWindow("Open a PXF file")
	w.Resize(geo.NewSize(700, 320))
	w.SetContent(content())
	bellui.ShowAndRun(w)
}

func content() core.CanvasObject {
	if len(os.Args) < 2 {
		return widget.NewLabel("Pass a PXF file as the first argument.")
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		return widget.NewLabel(err.Error())
	}
	grid, err := openPXF(data)
	if err != nil {
		return widget.NewLabel(err.Error())
	}
	return grid
}
