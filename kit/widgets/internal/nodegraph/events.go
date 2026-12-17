// SPDX-License-Identifier: GPL-3.0-or-later

package nodegraph

// Graph node change kinds (the kit's EV_MOVED, EV_SELECT, EV_VALUE, EV_COLLAPSE, EV_LINKS, EV_DELETE and EV_ORDER).
const (
	NodeEventMove     = 1
	NodeEventSelect   = 2
	NodeEventValue    = 3
	NodeEventCollapse = 4
	NodeEventLinks    = 10
	NodeEventDelete   = 11
	NodeEventOrder    = 12
)

// State is GNode: a graph node's geometry and interaction state.
type State struct {
	Inputs, Outputs  []*Port
	X, Y, Width      float32 // Blender units (node.location, node.width), y down
	DragX0, DragY0   float32
	BodyHeight       float32
	Active, Selected bool
}
