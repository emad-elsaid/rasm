// SPDX-License-Identifier: GPL-3.0-or-later

package graphnode

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/nodegraph"
)

// Socket describes a visual input or output on a graph node.
type Socket = nodegraph.Socket

// Opt configures the sockets, appearance and body of a graph node.
type Opt struct {
	Inputs    []Socket
	Outputs   []Socket
	Location  [2]float64
	Width     float64    // 0 keeps upstream's 140
	Kind      string     // header color key; empty uses the fallback color
	Color     *kit.Color // overrides Kind's header color
	Collapsed bool
	Body      kit.Widget // A sole unnamed output shares the body's first row.
	OnChange  func(node *GraphNode, what string, value any)
}
