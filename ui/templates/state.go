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
func onOff(v bool) float64 {
	if v {
		return 1
	}
	return 0
}

// findClass is a depth-first class lookup in a component's children.
func findClass(n *kit.Node, cls *kit.Class) *kit.Node {
	if n == nil {
		return nil
	}
	for _, c := range n.Kids {
		if kit.SameClass(c, cls) {
			return c
		}
		if d := findClass(c, cls); d != nil {
			return d
		}
	}
	return nil
}
