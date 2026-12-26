// SPDX-License-Identifier: GPL-3.0-or-later

package graphnode

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
)

// Opt configures the sockets, appearance and body of a graph node.
type Opt struct {
	Inputs    []Socket
	Outputs   []Socket
	Location  [2]float64
	Width     float64       // 0 uses 140
	Kind      string        // header color key; empty uses the fallback color
	Color     *colors.Color // overrides Kind's header color
	Collapsed bool
	Body      rasm.Widget // A sole unnamed output shares the body's first row.
	OnChange  func(node *GraphNode, what string, value any)
}
