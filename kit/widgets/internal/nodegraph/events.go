// SPDX-License-Identifier: GPL-3.0-or-later

package nodegraph

// Graph node change events.
const (
	NodeEventMove     = 1
	NodeEventSelect   = 2
	NodeEventValue    = 3
	NodeEventCollapse = 4
	NodeEventLinks    = 10
	NodeEventDelete   = 11
	NodeEventOrder    = 12
)

// State tracks a graph node's geometry and interactions.
type State struct {
	Inputs, Outputs  []*Port
	X, Y, Width      float32 // graph units, y down
	DragX0, DragY0   float32
	BodyHeight       float32
	Active, Selected bool
}
