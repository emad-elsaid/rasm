// Leaf widget state: the component-specific data a node's handler
// carries next to the shared callbacks.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui/core"
)

type leafState struct {
	video         *videoMeta
	treeColumns   []string
	vectorNotify  func()
	rampNotify    func()
	curveNotify   func()
	curveChannels []string
	idIcon        string
	idNew         func(string)
	idUnlink      func()
	pathDir       bool
	pathBrowse    func() string
}

// leafOf is the leaf state stored on n, or nil when it has none.
func leafOf(n *kit.Node) *leafState {
	s, _ := core.Ext(n).(*leafState)
	return s
}

// setLeaf merges s into n's leaf state.
func setLeaf(n *kit.Node, s *leafState) {
	if n == nil || s == nil {
		return
	}
	if old := leafOf(n); old != nil {
		old.merge(s)
		return
	}
	core.SetExt(n, s)
}

func (s *leafState) merge(o *leafState) {
	if o.video != nil {
		s.video = o.video
	}
	if o.treeColumns != nil {
		s.treeColumns = o.treeColumns
	}
	if o.vectorNotify != nil {
		s.vectorNotify = o.vectorNotify
	}
	if o.rampNotify != nil {
		s.rampNotify = o.rampNotify
	}
	if o.curveNotify != nil {
		s.curveNotify = o.curveNotify
	}
	if o.curveChannels != nil {
		s.curveChannels = o.curveChannels
	}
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
