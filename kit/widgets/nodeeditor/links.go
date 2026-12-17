// SPDX-License-Identifier: GPL-3.0-or-later

package nodeeditor

import (
	"slices"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/graphnode"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/nodegraph"
)

// Graph node change kinds (the kit's EV_MOVED, EV_SELECT, EV_VALUE, EV_COLLAPSE, EV_LINKS, EV_DELETE and EV_ORDER).
const (
	NodeEventMove     = nodegraph.NodeEventMove
	NodeEventSelect   = nodegraph.NodeEventSelect
	NodeEventValue    = nodegraph.NodeEventValue
	NodeEventCollapse = nodegraph.NodeEventCollapse
	NodeEventLinks    = nodegraph.NodeEventLinks
	NodeEventDelete   = nodegraph.NodeEventDelete
	NodeEventOrder    = nodegraph.NodeEventOrder
)

// NodeEditorNodeLinks is upstream's NodeEditor.links.
func NodeEditorNodeLinks(n *NodeEditor) []NodeLink {
	if n == nil {
		return nil
	}
	ks := linksGet(n)

	out := make([]NodeLink, 0, len(ks))
	for _, k := range ks {
		out = append(out, NodeLink{
			From: n.node(k.From), To: n.node(k.To),
			FromIndex: k.From, ToIndex: k.To, Out: k.Out, In: k.In,
		})
	}

	return out
}

// SetNodeEditorLinks replaces the links without notifying, as upstream's links setter does.
func SetNodeEditorLinks(n *NodeEditor, links []NodeLink) {
	n.applyLinks(links, false)
}

// ReplaceLinks replaces the graph links and emits a links change event.
func (n *NodeEditor) ReplaceLinks(links []NodeLink) {
	n.applyLinks(links, true)
}

func (n *NodeEditor) applyLinks(links []NodeLink, notify bool) {
	if n == nil {
		return
	}

	indexed := make([]indexedLink, 0, len(links))
	for _, l := range links {
		f, t := l.FromIndex, l.ToIndex
		if l.From != nil {
			f = slices.Index(n.Kids, &l.From.Base)
		}
		if l.To != nil {
			t = slices.Index(n.Kids, &l.To.Base)
		}
		indexed = append(indexed, indexedLink{f, l.Out, t, l.In})
	}
	kit.Stale(n)
	linksSetEx(n, indexed, notify)
}

// NodeEditorNodes is upstream's NodeEditor.nodes, a copy of the children.
func NodeEditorNodes(n *NodeEditor) []*graphnode.GraphNode {
	if n == nil || len(n.Kids) == 0 {
		return nil
	}

	nodes := make([]*graphnode.GraphNode, len(n.Kids))
	for i, node := range n.nodes {
		nodes[i] = node
	}

	return nodes
}

// NodeEditorAddNode adds a node and keeps the existing links, as upstream's add_node does.
func NodeEditorAddNode(n *NodeEditor, node *graphnode.GraphNode) *graphnode.GraphNode {
	return NodeEditorInsert(n, -1, node)
}

// NodeEditorInsert adds a node at index and keeps the links, as upstream's insert does.
func NodeEditorInsert(n *NodeEditor, index int, node *graphnode.GraphNode) *graphnode.GraphNode {
	if n == nil || node == nil {
		return nil
	}
	links := NodeEditorNodeLinks(n)
	n.AddAt(node, index)
	SetNodeEditorLinks(n, links)

	return node
}

// NodeEditorReplace substitutes a node while keeping the editor links.
func NodeEditorReplace(n *NodeEditor, old, replacement *graphnode.GraphNode) bool {
	if n == nil || old == nil || replacement == nil || old.Parent != &n.Base {
		return false
	}
	links := NodeEditorNodeLinks(n)
	// the slot counts the children without replacement, as Component.replace does
	index, at := -1, 0

	for _, k := range n.nodes {
		if k == replacement {
			continue
		}
		if k == old {
			index = at
		}
		at++
	}
	if index < 0 {
		return false
	}
	n.Remove(old)
	n.AddAt(replacement, index)

	for i := range links {
		if links[i].From == old {
			links[i].From = replacement
		}
		if links[i].To == old {
			links[i].To = replacement
		}
	}
	SetNodeEditorLinks(n, links)

	return true
}

// NodeEditorClear removes every node and link, as upstream's clear does.
func NodeEditorClear(n *NodeEditor) {
	if n == nil {
		return
	}

	for _, k := range NodeEditorNodes(n) {
		n.Remove(k)
	}
	SetNodeEditorLinks(n, nil)
}

// NodeEditorRemoveNode removes a node, its links with it.
func NodeEditorRemoveNode(n *NodeEditor, node *graphnode.GraphNode) {
	if n == nil || node == nil || node.Parent != &n.Base {
		return
	}
	n.Remove(node)
}

// NodeEditorSelected is upstream's NodeEditor.selected.
func NodeEditorSelected(n *NodeEditor) []*graphnode.GraphNode {
	if n == nil {
		return nil
	}

	out := make([]*graphnode.GraphNode, 0, len(n.Kids))
	for _, k := range n.nodes {
		if k.IsSelected() {
			out = append(out, k)
		}
	}

	return out
}
