// SPDX-License-Identifier: GPL-3.0-or-later

package nodeeditor

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/graphnode"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/nodegraph"
)

// Port is a typed data endpoint for a visual socket.
type Port = nodegraph.Port

// OutputPort stores the latest value and returns its synchronous publisher.
func OutputPort[T any]() (*Port, func(T)) {
	return nodegraph.OutputPort[T]()
}

// InputPort receives the linked output's value, or fallback on disconnection.
func InputPort[T any](receive func(T), fallback T) *Port {
	return nodegraph.InputPort(receive, fallback)
}

func portAt(ports []*Port, i int) *Port {
	if i < 0 || i >= len(ports) {
		return nil
	}

	return ports[i]
}

func linkPorts(editor *NodeEditor, l indexedLink) (out, in *Port) {
	return portAt(editor.node(l.From).State.Outputs, l.Out), portAt(editor.node(l.To).State.Inputs, l.In)
}

func validLinks(editor *NodeEditor, links []indexedLink) ([]indexedLink, map[*Port]*Port, []*Port) {
	valid := make([]indexedLink, 0, len(links))
	sources := make(map[*Port]*Port)
	var inputs []*Port

	for _, l := range links {
		if min(l.From, l.To) < 0 || max(l.From, l.To) >= len(editor.Kids) {
			continue
		}
		out, in := linkPorts(editor, l)
		if !nodegraph.Compatible(out, in) || sources[in] != nil {
			continue
		}
		if in != nil {
			sources[in] = out
			inputs = append(inputs, in)
		}
		valid = append(valid, l)
		if len(valid) == maxLinks {
			break
		}
	}

	return valid, sources, inputs
}

// BindPorts associates the node's visual sockets with optional data endpoints in socket order.
func BindPorts(n *graphnode.GraphNode, inputs, outputs []*Port) {
	if n != nil {
		n.State.Inputs, n.State.Outputs = inputs, outputs
	}
}

func syncPorts(editor *NodeEditor, next map[*Port]*Port, inputs []*Port) {
	prev := editor.data.inputs
	editor.data.inputs = inputs
	nodegraph.SyncPorts(prev, next, inputs)
}
