// Widget state and the small helpers the leaf constructors share.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package widgets

import (
	core "github.com/emad-elsaid/bui-go/ui/core"

	"github.com/emad-elsaid/bui-go/kit"
)

type leafState struct {
	vectorNotify func()
}

func leafOf(n *kit.Node) *leafState {
	return core.ExtOf[leafState](n)
}

func setLeaf(n *kit.Node, s *leafState) {
	core.SetExtMerged(n, s, (*leafState).merge)
}

func (s *leafState) merge(o *leafState) {
	if o.vectorNotify != nil {
		s.vectorNotify = o.vectorNotify
	}
}

func emitClick(n *kit.Node, cb func()) {
	if cb != nil {
		core.On(n, core.Handlers{Click: cb})
	}
}
