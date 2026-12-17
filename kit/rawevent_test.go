// Test-only bridge from the typed event to the old (kind, ref, a, b)
// shape, so pre-existing assertions keep checking the same numbers.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import "strconv"

// rawOf maps a delivered event back to (node, kind, ref, a, b).
func rawOf(e Event) (*Base, int, any, float64, float64) {
	switch ev := e.(type) {
	case ChangeEvent:
		return ev.N, EvChange, ev.Item, ev.A, ev.B
	case ToggleEvent:
		return ev.N, EvToggle, ev.Item, float64(ev.Column), Btof(ev.On)
	case MoveEvent:
		return ev.N, EvMove, nil, float64(ev.From), float64(ev.To)
	case RenameEvent:
		return ev.N, EvRename, nil, float64(ev.Row), 0
	case ActivateEvent:
		return ev.N, EvActivate, nil, float64(ev.Index), 0
	case ClickEvent:
		return ev.N, EvClick, nil, ev.Index, 0
	case SubmitEvent:
		return ev.N, EvSubmit, nil, ev.A, ev.B
	case BrowseEvent:
		return ev.N, EvBrowse, nil, 0, 0
	case ViewEvent:
		return ev.N, EvView, nil, 0, 0
	case ScrollEvent:
		return ev.N, EvScroll, nil, float64(ev.Mode), ev.Amount
	case ConfigureEvent:
		return ev.N, EvConfigure, nil, float64(ev.W), float64(ev.H)
	case AreaEvent:
		return ev.N, EvArea, nil, float64(ev.A), float64(ev.B)
	case ResizeEvent:
		return ev.N, EvResize, nil, float64(ev.Side), Btof(ev.Active)
	}

	return rawInputOf(e)
}

func rawInputOf(e Event) (*Base, int, any, float64, float64) {
	switch ev := e.(type) {
	case GestureEvent:
		ref := strconv.Itoa(ev.Mods) + " " + strconv.Itoa(ev.Kind) + " " + strconv.Itoa(ev.X) + " " + strconv.Itoa(ev.Y)

		return ev.N, EvGesture, ref, float64(ev.Amount), 0
	case KeyEvent:
		if ev.Down {
			return ev.N, EvKey, ev.Text + "\t" + ev.Keysym, float64(ev.Mods), 0
		}

		return ev.N, EvKeyRelease, "\t" + ev.Keysym, float64(ev.Mods), 0
	case KeyReleaseEvent:
		return ev.N, EvKeyRelease, "\t" + ev.Keysym, float64(ev.Mods), 0
	case WheelEvent:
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

		return ev.N, EvWheel, ref, ev.Delta, ev.Precise
	case PointerEvent:
		ref := strconv.Itoa(ev.Mods) + " " + strconv.Itoa(ev.Button)

		return ev.N, int(ev.Kind), ref, float64(ev.X), float64(ev.Y)
	case CallEvent:
		return ev.N, EvCall, ev.Fn, 0, 0
	case RawEvent:
		return ev.N, int(ev.Kind), ev.Ref, ev.A, ev.B
	}

	return nil, 0, nil, 0, 0
}
