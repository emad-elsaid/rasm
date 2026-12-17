// Media state and the helper the media constructors share.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package media

import (
	"github.com/emad-elsaid/bui-go/ui/core"

	"github.com/emad-elsaid/bui-go/kit"
)

type leafState struct {
	video *videoMeta
}

func leafOf(n *kit.Node) *leafState {
	return core.ExtOf[leafState](n)
}

func setLeaf(n *kit.Node, s *leafState) {
	core.SetExtMerged(n, s, (*leafState).merge)
}

func (s *leafState) merge(o *leafState) {
	if o.video != nil {
		s.video = o.video
	}
}
