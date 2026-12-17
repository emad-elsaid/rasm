// Template state and the helpers the template constructors share.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package templates

import (
	"github.com/emad-elsaid/bui-go/ui/core"

	"github.com/emad-elsaid/bui-go/kit"
)

type leafState struct {
	idIcon     string
	idNew      func(string)
	idUnlink   func()
	pathDir    bool
	pathBrowse func() string
}

func leafOf(n *kit.Node) *leafState {
	return core.ExtOf[leafState](n)
}

func setLeaf(n *kit.Node, s *leafState) {
	core.SetExtMerged(n, s, (*leafState).merge)
}

func (s *leafState) merge(o *leafState) {
	if o.idIcon != "" {
		s.idIcon = o.idIcon
	}
	if o.idNew != nil {
		s.idNew = o.idNew
	}
	if o.idUnlink != nil {
		s.idUnlink = o.idUnlink
	}
	if o.pathDir {
		s.pathDir = true
	}
	if o.pathBrowse != nil {
		s.pathBrowse = o.pathBrowse
	}
}
