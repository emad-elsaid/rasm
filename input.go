// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"strconv"
	"time"

	"github.com/emad-elsaid/rasm/input"
)

type pointerLocker interface {
	LockPointer(x, y int) func() bool
}

const (
	doubleClickInterval = 350 * time.Millisecond
	doubleClickPx       = 4
)

func keyModsMatch(mods int, k *keyBinding) bool {
	return mods&(input.Shift|input.Ctrl|input.Alt) == k.Mods
}

// deepest finds the deepest visible node, including noninteractive nodes.
func deepest(n *Base, x, y int) *Base {
	if !n.Visible() || !n.Contains(x, y) || n.clipExcludes(x, y) {
		return nil
	}

	if _, passive := n.widget.(HoverLayer); passive {
		return n
	}

	for i := n.ChildCount() - 1; i >= 0; i-- {
		child := n.ChildBase(i)
		if child.parent != n {
			continue
		}

		if f := deepest(child, x, y); f != nil {
			return f
		}
	}

	return n
}

// rawEvent forwards formatted event details to a node with raw events enabled.
func rawEvent(n *Base, kind, mods int, e *input.Event, button int) {
	if !n.EventsEnabled() {
		return
	}

	if kind == EvKey && e != nil {
		Emit(n, kind, e.Text+"\t"+e.Keysym, float64(mods), 0)

		return
	}

	if kind == EvWheel && e != nil {
		// mods, button, phase, then the position relative to the node
		Emit(
			n,
			kind,
			strconv.Itoa(
				mods,
			)+" "+strconv.Itoa(
				button,
			)+" "+strconv.Itoa(
				e.Phase,
			)+" "+strconv.Itoa(
				e.Lx,
			)+" "+strconv.Itoa(
				e.Ly,
			),
			float64(e.Delta),
			float64(e.WheelY),
		)

		return
	}

	a, b := 0, 0
	if e != nil {
		a, b = e.X-n.Box().X, e.Y-n.Box().Y
	}

	Emit(n, kind, strconv.Itoa(mods)+" "+strconv.Itoa(button), float64(a), float64(b))
}

func nodeEvent(n *Base, kind, mods int, e *input.Event) {
	rawEvent(n, kind, mods, e, 1)
}

func signf(v float32) int {
	if v > 0 {
		return 1
	}

	if v < 0 {
		return -1
	}

	return 0
}

func wheelStart(target *Base, x, y int) *Base {
	// An ancestor listening for raw events can mask padding inside a scrollable child.
	if target != nil && target.EventsEnabled() && target.Meta.Flags&ClsInteractive == 0 {
		for n := range deepest(target, x, y).Lineage() {
			if n == target {
				break
			}

			if _, ok := n.widget.(WheelHandler); ok && n.Enabled() {
				return n
			}
		}
	}

	return target
}

func offerPrecise(n, target *Base, e input.Event, dx, dy float32, pixels bool) bool {
	e.WheelX, e.WheelY = dx, dy

	if pixels {
		notch := 2 * float32(n.Ctx().Unit())

		e.WheelX, e.WheelY = dx/notch, dy/notch
	}

	return offerWheel(n, target, e)
}

func offerStep(n, target *Base, e input.Event, distance float32, pixels bool) bool {
	if pixels {
		e.WheelY = distance
	}

	return offerWheel(n, target, e)
}

func offerWheel(n, target *Base, e input.Event) bool {
	if target != nil {
		ctx := target.Ctx()
		raw := e

		raw.Lx, raw.Ly = e.X-target.Box().X, e.Y-target.Box().Y
		nodeEvent(target, EvWheel, raw.Mods, &raw)

		if ctx != nil && ctx.closed {
			return true
		}
	}

	if handler, ok := n.widget.(WheelHandler); ok {
		return handler.Wheel(&e) != 0
	}

	return n.Meta.Flags&ClsValue != 0 && ValueWheel(n, &e) != 0
}
