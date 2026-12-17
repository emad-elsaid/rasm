// SPDX-License-Identifier: GPL-3.0-or-later

package nodeeditor

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/graphnode"
)

// NodeLink connects output Out to input In, using indices when From or To is nil.
type NodeLink struct {
	From, To           *graphnode.GraphNode
	FromIndex, ToIndex int
	Out, In            int
}

// Opt configures the canvas, initial links and change callbacks.
type Opt struct {
	kit.Opt
	Links    []NodeLink
	Height   *float64 // natural height in units; nil keeps the kit's 14
	OnLinks  func(links []NodeLink)
	OnDelete func(nodes []*graphnode.GraphNode)
}
