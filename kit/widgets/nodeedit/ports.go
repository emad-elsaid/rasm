// SPDX-License-Identifier: GPL-3.0-or-later

package nodeedit

import (
	"reflect"
	"slices"

	"github.com/emad-elsaid/bui-go/kit"
)

// Port extends kit_nodes.c's visual socket with a typed source or receiver.
type Port struct {
	value   any
	receive func(*Port)
	source  *Port
	targets []*Port
	sending bool
	pending bool
}

// NewOutput stores the latest value and returns its synchronous publisher.
func NewOutput[T any]() (*Port, func(T)) {
	var value T
	p := &Port{value: &value}

	return p, func(v T) {
		if p.sending {
			return
		}
		value = v
		p.sending = true
		defer func() { p.sending = false }()

		for _, target := range p.targets {
			if target.source == p {
				target.pending = false
				target.receive(p)
			}
		}
	}
}

// NewInput receives the linked output's value, or fallback on disconnection.
func NewInput[T any](receive func(T), fallback T) *Port {
	return &Port{value: &fallback, receive: func(source *Port) {
		if receive == nil {
			return
		}
		if source == nil {
			receive(fallback)

			return
		}
		receive(*source.value.(*T))
	}}
}

func (p *Port) connect(source *Port) {
	if p.source == source {
		return
	}
	if old := p.source; old != nil {
		old.targets = slices.DeleteFunc(slices.Clone(old.targets), func(t *Port) bool { return t == p })
	}
	p.source = source
	if source != nil {
		source.targets = append(source.targets, p)
	}
	p.pending = true
}

func portAt(ports []*Port, i int) *Port {
	if i < 0 || i >= len(ports) {
		return nil
	}

	return ports[i]
}

func linkPorts(editor *kit.Node, l Link) (out, in *Port) {
	return portAt(gn(editor.Kids[l.From]).outputs, l.Out), portAt(gn(editor.Kids[l.To]).inputs, l.In)
}

func compatible(out, in *Port) bool {
	if out == nil || in == nil {
		return out == in
	}

	return out.receive == nil && in.receive != nil && reflect.TypeOf(out.value) == reflect.TypeOf(in.value)
}

func validLinks(editor *kit.Node, links []Link) ([]Link, map[*Port]*Port, []*Port) {
	valid := make([]Link, 0, len(links))
	sources := make(map[*Port]*Port)
	var inputs []*Port

	for _, l := range links {
		if min(l.From, l.To) < 0 || max(l.From, l.To) >= len(editor.Kids) {
			continue
		}
		out, in := linkPorts(editor, l)
		if !compatible(out, in) || sources[in] != nil {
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
func BindPorts(n *kit.Node, inputs, outputs []*Port) {
	gn(n).inputs, gn(n).outputs = inputs, outputs
}

func syncPorts(editor *kit.Node, next map[*Port]*Port, inputs []*Port) {
	d := ed(editor)
	prev := d.inputs
	d.inputs = inputs

	// Finish rewiring before callbacks can publish or change the graph again.
	for _, in := range prev {
		if next[in] == nil {
			in.connect(nil)
		}
	}

	for _, in := range inputs {
		in.connect(next[in])
	}

	for _, in := range slices.Concat(prev, inputs) {
		if in.pending {
			in.pending = false
			in.receive(in.source)
		}
	}
}
