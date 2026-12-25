// SPDX-License-Identifier: GPL-3.0-or-later

package nodeeditor

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
)

// NodeLink connects output Out to input In, using indices when From or To is nil.
type NodeLink struct {
	From, To           *graphnode.GraphNode
	FromIndex, ToIndex int
	Out, In            int
}

// Opt configures the canvas, initial links and change callbacks.
type Opt struct {
	rasm.Opt
	Tooltip  string
	Links    []NodeLink
	Height   *float64 // natural height in units; nil keeps Rasm's 14
	OnLinks  func(links []NodeLink)
	OnDelete func(nodes []*graphnode.GraphNode)
}
