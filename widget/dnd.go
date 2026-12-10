package widget

import (
	"gioui.org/f32"
	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/io/transfer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
)

// Draggable makes a widget draggable.
type Draggable struct {
	// Type contains the MIME type.
	Type string
	// Contents supplies the drag data when requested.
	// It is used from a single yet unspecified goroutine.
	Contents transfer.Contents

	drag     gesture.Drag
	click    f32.Point
	pos      f32.Point
	dragging bool
}

func (d *Draggable) Layout(gtx layout.Context, w, drag layout.Widget) layout.Dimensions {
	if !gtx.Enabled() {
		return w(gtx)
	}
	dims := w(gtx)

	stack := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
	d.drag.Add(gtx.Ops)
	event.Op(gtx.Ops, d)
	stack.Pop()

	if drag != nil && d.drag.Pressed() {
		rec := op.Record(gtx.Ops)
		op.Offset(d.pos.Round()).Add(gtx.Ops)
		drag(gtx)
		op.Defer(gtx.Ops, rec.Stop())
	}

	return dims
}

// Dragging returns whether d is being dragged.
func (d *Draggable) Dragging() bool {
	return d.drag.Dragging() || d.dragging
}

// Update processes drag events for d.
func (d *Draggable) Update(gtx layout.Context) {
	pos := d.pos
	for {
		ev, ok := d.drag.Update(gtx.Metric, gtx.Source, gesture.Both)
		if !ok {
			break
		}
		switch ev.Kind {
		case pointer.Press:
			d.click = ev.Position
			pos = f32.Point{}
		case pointer.Drag, pointer.Release:
			pos = ev.Position.Sub(d.click)
		}
	}
	d.pos = pos

	var types []string
	if d.Type != "" {
		types = []string{d.Type}
	}
	for {
		e, ok := gtx.Event(transfer.SourceFilter{
			Target:   d,
			Types:    types,
			Contents: d.Contents,
		})
		if !ok {
			break
		}
		switch e.(type) {
		case transfer.InitiateSourceEvent:
			d.dragging = true
		case transfer.CancelEvent:
			d.dragging = false
		}
	}
}

// Pos returns the drag position relative to its initial click position.
func (d *Draggable) Pos() f32.Point {
	return d.pos
}
