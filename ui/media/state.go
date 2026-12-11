// Media state and the helper the media constructors share.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package media

import (
	. "github.com/emad-elsaid/bui-go/ui/core"

	"github.com/emad-elsaid/bui-go/kit"
)

type leafState struct {
	video *videoMeta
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
	if o.video != nil {
		s.video = o.video
	}
}

func newNode(o Opts, typ string) *kit.Node { return NewNode(o, typ) }
