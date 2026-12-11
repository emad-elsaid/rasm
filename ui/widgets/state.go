// Widget state and the small helpers the leaf constructors share.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package widgets

import (
	. "github.com/emad-elsaid/bui-go/ui/core"

	"github.com/emad-elsaid/bui-go/kit"
)

type leafState struct {
	vectorNotify func()
}

func leafOf(n *kit.Node) *leafState {
	s, _ := Ext(n).(*leafState)
	return s
}

func setLeaf(n *kit.Node, s *leafState) {
	if n == nil || s == nil {
		return
	}
	if old := leafOf(n); old != nil {
		old.merge(s)
		return
	}
	SetExt(n, s)
}

func (s *leafState) merge(o *leafState) {
	if o.vectorNotify != nil {
		s.vectorNotify = o.vectorNotify
	}
}

func newNode(o Opts, typ string) *kit.Node { return NewNode(o, typ) }

func emitClick(n *kit.Node, cb func()) {
	if cb != nil {
		On(n, Handlers{Click: cb})
	}
}

func onOff(v bool) float64 {
	if v {
		return 1
	}
	return 0
}
