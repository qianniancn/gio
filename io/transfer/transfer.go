// SPDX-License-Identifier: Unlicense OR MIT

// Package transfer contains operations and events for brokering data transfers.
//
// The transfer protocol is as follows:
//
//   - Data sources use [SourceFilter] to declare the MIME types they offer
//     and provide a [Contents] implementation to supply the data on demand.
//   - When a drag begins, the active source receives an [InitiateSourceEvent].
//   - Drop targets receive an [InitiateTargetEvent] when a drag is offered.
//   - The target that receives the drop gets a [DataEvent].
//   - A [CancelEvent] tells a source or target to clear its drag state.
package transfer

import (
	"io"

	"gioui.org/f32"
	"gioui.org/io/event"
)

// SourceFilter filters for [InitiateSourceEvent] and [CancelEvent]
// and provides the content of a transfer.
// Use multiple filters to offer multiple types.
type SourceFilter struct {
	// Target is a tag included in a previous event.Op.
	Target event.Tag
	// Types are the MIME types supported by this source.
	Types []string
	// Contents of the source. It is used from a single
	// yet unspecified goroutine.
	Contents Contents
}

// Contents represent the contents of a data transfer.
type Contents interface {
	// ContentsFor returns the content for a MIME type or nil if the type
	// is not supported.
	ContentsFor(mime string) io.ReadCloser
}

// TargetFilter filters for any [DataEvent] whose type matches a MIME type
// as well as [InitiateTargetEvent] and [CancelEvent]. Use multiple filters to accept
// multiple types.
type TargetFilter struct {
	// Target is a tag included in a previous event.Op.
	Target event.Tag
	// Type is the MIME type accepted by this target.
	Type string
}

// InitiateSourceEvent is sent to the active data source when a drag begins.
type InitiateSourceEvent struct{}

func (InitiateSourceEvent) ImplementsEvent() {}

// InitiateTargetEvent is sent to drop targets when a drag is offered.
type InitiateTargetEvent struct {
	// Types lists the offered MIME types.
	Types []string
}

func (InitiateTargetEvent) ImplementsEvent() {}

// CancelEvent is sent to data sources and targets to cancel the
// effects of an InitiateSourceEvent or InitiateTargetEvent.
type CancelEvent struct{}

func (CancelEvent) ImplementsEvent() {}

// DataMethod specifies the method used to transfer data.
type DataMethod int

const (
	// Clipboard indicates data from the clipboard.
	Clipboard DataMethod = iota
	// Drop indicates data from a drag-and-drop operation.
	Drop
)

// DataEvent is sent to the target receiving the transfer.
type DataEvent struct {
	// Method specifies the transfer method.
	Method DataMethod
	// Position is the drop location in window coordinates.
	// It is only meaningful when Method is Drop.
	Position f32.Point
	// Type is the MIME type of Data.
	Type string
	// Open returns the transfer data. It is only valid to call Open in the
	// frame that receives the event. The caller must close the returned reader.
	// For [Drop], read and close the reader in a separate goroutine.
	// Reading on the window event loop can block the transfer itself.
	// For file drops of type "text/uri-list", the reader returns file URIs
	// separated by newlines, not the contents of the files.
	Open func() io.ReadCloser
}

func (DataEvent) ImplementsEvent() {}

func (SourceFilter) ImplementsFilter() {}
func (TargetFilter) ImplementsFilter() {}
