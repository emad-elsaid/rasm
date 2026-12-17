// Test-only bridge from the typed event to the old (kind, ref, a, b)
// shape, so pre-existing assertions keep checking the same numbers.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodel

import (
	"strconv"

	"github.com/emad-elsaid/bui-go/kit"
)

// rawOf maps a delivered event back to (node, kind, ref, a, b).
func rawOf(e kit.Event) (*kit.Base, int, any, float64, float64) {
	switch ev := e.(type) {
	case kit.ChangeEvent:
		return ev.N, kit.EvChange, ev.Item, ev.A, ev.B
	case kit.ToggleEvent:
		return ev.N, kit.EvToggle, ev.Item, float64(ev.Column), kit.Btof(ev.On)
	case kit.MoveEvent:
		return ev.N, kit.EvMove, nil, float64(ev.From), float64(ev.To)
	case kit.RenameEvent:
		return ev.N, kit.EvRename, nil, float64(ev.Row), 0
	case kit.ActivateEvent:
		return ev.N, kit.EvActivate, nil, float64(ev.Index), 0
	case kit.ClickEvent:
		return ev.N, kit.EvClick, nil, ev.Index, 0
	case kit.SubmitEvent:
		return ev.N, kit.EvSubmit, nil, ev.A, ev.B
	case kit.BrowseEvent:
		return ev.N, kit.EvBrowse, nil, 0, 0
	case kit.ViewEvent:
		return ev.N, kit.EvView, nil, 0, 0
	case kit.ScrollEvent:
		return ev.N, kit.EvScroll, nil, float64(ev.Mode), ev.Amount
	case kit.ConfigureEvent:
		return ev.N, kit.EvConfigure, nil, float64(ev.W), float64(ev.H)
	case kit.AreaEvent:
		return ev.N, kit.EvArea, nil, float64(ev.A), float64(ev.B)
	case kit.ResizeEvent:
		return ev.N, kit.EvResize, nil, float64(ev.Side), kit.Btof(ev.Active)
	case kit.CallEvent:
		return ev.N, kit.EvCall, ev.Fn, 0, 0
	case kit.RawEvent:
		return ev.N, int(ev.Kind), ev.Ref, ev.A, ev.B
	}

	return rawInput(e)
}

func rawInput(e kit.Event) (*kit.Base, int, any, float64, float64) {
	switch ev := e.(type) {
	case kit.GestureEvent:
		ref := strconv.Itoa(ev.Mods) + " " + strconv.Itoa(ev.Kind) + " " + strconv.Itoa(ev.X) + " " + strconv.Itoa(ev.Y)

		return ev.N, kit.EvGesture, ref, float64(ev.Amount), 0
	case kit.KeyEvent:
		if ev.Down {
			return ev.N, kit.EvKey, ev.Text + "\t" + ev.Keysym, float64(ev.Mods), 0
		}

		return ev.N, kit.EvKeyRelease, "\t" + ev.Keysym, float64(ev.Mods), 0
	case kit.KeyReleaseEvent:
		return ev.N, kit.EvKeyRelease, "\t" + ev.Keysym, float64(ev.Mods), 0
	case kit.WheelEvent:
		ref := strconv.Itoa(
			ev.Mods,
		) + " " + strconv.Itoa(
			ev.Button,
		) + " " + strconv.Itoa(
			ev.Phase,
		) + " " + strconv.Itoa(
			ev.Lx,
		) + " " + strconv.Itoa(
			ev.Ly,
		)

		return ev.N, kit.EvWheel, ref, ev.Delta, ev.Precise
	case kit.PointerEvent:
		ref := strconv.Itoa(ev.Mods) + " " + strconv.Itoa(ev.Button)

		return ev.N, int(ev.Kind), ref, float64(ev.X), float64(ev.Y)
	}

	return nil, 0, nil, 0, 0
}
