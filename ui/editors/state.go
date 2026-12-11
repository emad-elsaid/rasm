// Editor state and the helpers the editor constructors share.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package editors

import (
	. "github.com/emad-elsaid/bui-go/ui/core"

	"github.com/emad-elsaid/bui-go/kit"
)

type leafState struct {
	rampNotify    func()
	curveNotify   func()
	curveChannels []string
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
	if o.rampNotify != nil {
		s.rampNotify = o.rampNotify
	}
	if o.curveNotify != nil {
		s.curveNotify = o.curveNotify
	}
	if o.curveChannels != nil {
		s.curveChannels = o.curveChannels
	}
}

func newNode(o Opts, typ string) *kit.Node { return NewNode(o, typ) }
