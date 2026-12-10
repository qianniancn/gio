package widget

import (
	"image"
	"io"
	"strings"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
)

type testContents func(mime string) io.ReadCloser

func (f testContents) ContentsFor(mime string) io.ReadCloser {
	return f(mime)
}

func TestDraggable(t *testing.T) {
	var r input.Router
	gtx := layout.Context{
		Constraints: layout.Exact(image.Pt(100, 100)),
		Source:      r.Source(),
		Ops:         new(op.Ops),
	}

	reader := io.NopCloser(strings.NewReader("hello"))
	drag := &Draggable{
		Type: "file",
		Contents: testContents(func(mime string) io.ReadCloser {
			if mime != "file" {
				return nil
			}
			return reader
		}),
	}
	drag.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: gtx.Constraints.Min}
	}, nil)

	drag.Update(gtx)
	r.Frame(gtx.Ops)
	r.Queue(
		pointer.Event{
			Source:   pointer.Mouse,
			Buttons:  pointer.ButtonPrimary,
			Position: f32.Pt(5, 5),
			Kind:     pointer.Press,
		},
		pointer.Event{
			Source:   pointer.Mouse,
			Buttons:  pointer.ButtonPrimary,
			Position: f32.Pt(6, 5),
			Kind:     pointer.Move,
		},
	)
	if types := r.BeginDrag(0); len(types) != 1 || types[0] != drag.Type {
		t.Fatalf("unexpected drag types: %v", types)
	}
	drag.Update(gtx)
	if !drag.Dragging() {
		t.Fatal("expected Dragging to be true after BeginDrag")
	}
	data := r.RequestDragData(drag.Type)
	if data != reader {
		t.Fatal("expected the offered reader")
	}
	data.Close()
	r.EndDrag()
	drag.Update(gtx)
	if drag.Dragging() {
		t.Fatal("expected Dragging to be false after EndDrag")
	}
}
