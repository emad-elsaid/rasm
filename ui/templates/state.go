// Template state and the helpers the template constructors share.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package templates

import (
	. "github.com/emad-elsaid/bui-go/ui/core"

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

func newNode(o Opts, typ string) *kit.Node { return NewNode(o, typ) }

func onOff(v bool) float64 {
	if v {
		return 1
	}
	return 0
}

// findDescendant is a depth-first type lookup in a component's children.
func findDescendant(n *kit.Node, typ string) *kit.Node {
	if n == nil {
		return nil
	}
	for _, c := range n.Kids {
		if c.Type() == typ {
			return c
		}
		if d := findDescendant(c, typ); d != nil {
			return d
		}
	}
	return nil
}
