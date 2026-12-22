// SPDX-License-Identifier: GPL-3.0-or-later

// Package nodegraph shares typed socket wiring between graph nodes and their editor.
package nodegraph

import "slices"

// Port connects a visual socket to a typed source or receiver.
type Port struct {
	value   any
	accepts func(any) bool
	receive func(*Port)
	source  *Port
	targets []*Port
	sending bool
	pending bool
}

// OutputPort stores the latest value and returns its synchronous publisher.
func OutputPort[T any]() (*Port, func(T)) {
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

// InputPort receives the linked output's value, or fallback on disconnection.
func InputPort[T any](receive func(T), fallback T) *Port {
	p := &Port{accepts: func(value any) bool {
		_, ok := value.(*T)

		return ok
	}}

	p.receive = func(source *Port) {
		if receive == nil {
			return
		}

		if source == nil {
			receive(fallback)

			return
		}

		value, ok := source.value.(*T)
		if !ok {
			panic("nodegraph: incompatible port types")
		}

		receive(*value)
	}

	return p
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

// Compatible checks direction and value types for a link.
func Compatible(out, in *Port) bool {
	if out == nil || in == nil {
		return out == in
	}

	return out.receive == nil && in.accepts != nil && in.accepts(out.value)
}

// SyncPorts rewires the graph before delivering pending changes.
func SyncPorts(prev []*Port, next map[*Port]*Port, inputs []*Port) {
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

// Disconnect removes the input without notifying its receiver.
func Disconnect(in *Port) {
	in.connect(nil)

	in.pending = false
}
