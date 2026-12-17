// SPDX-License-Identifier: GPL-3.0-or-later
package core_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui/core"
	"github.com/emad-elsaid/bui-go/ui/core/coretest"
	"github.com/stretchr/testify/require"
)

func dispatchTarget() (*kit.Node, func(kit.Event)) {
	root := kit.NewColumn().BaseWidget()
	ctx := coretest.Bind(root)
	n := kit.NewLabel().BaseWidget()
	root.Add(n)

	return n, func(e kit.Event) { ctx.Deliver(n, e) }
}

func TestDispatchEveryKind(t *testing.T) {
	t.Run("change", func(t *testing.T) {
		n, send := dispatchTarget()
		var g struct {
			click           int
			change, changeA int
			changeB         float64
			toggle          bool
		}
		core.On(n, core.Handlers{
			Click:  func() { g.click++ },
			Change: func(*kit.Node) { g.change++ },
			ChangeArgs: func(_ *kit.Node, a, b float64) {
				g.changeA = int(a)
				g.changeB = b
			},
			Toggle: func(v bool) { g.toggle = v },
		})

		send(kit.ClickEvent{N: n})
		send(kit.ChangeEvent{N: n, A: 1, B: 0.5})

		require.Equal(t, 1, g.click)
		require.Equal(t, 1, g.change)
		require.Equal(t, 1, g.changeA)
		require.InDelta(t, 0.5, g.changeB, 1e-9)
		require.True(t, g.toggle) // EvChange carried A=1
	})

	t.Run("items", func(t *testing.T) {
		n, send := dispatchTarget()
		var g struct {
			pin              bool
			moveFrom, moveTo int
			treeCol          int
			treeRef          any
			treeValue        bool
			renameIndex      int
			renameText       string
			activate         int
			submitA, submitB float64
		}
		core.On(n, core.Handlers{
			Pin:  func(v bool) { g.pin = v },
			Move: func(from, to int) { g.moveFrom, g.moveTo = from, to },
			TreeToggle: func(_ *kit.Node, ref any, col int, value bool) {
				g.treeRef, g.treeCol, g.treeValue = ref, col, value
			},
			Rename:   func(_ *kit.Node, index int, text string) { g.renameIndex, g.renameText = index, text },
			Activate: func(_ *kit.Node, index int) { g.activate = index },
			Submit: func(_ *kit.Node, a, b float64) {
				g.submitA, g.submitB = a, b
			},
		})

		ref := &struct{ name string }{"row"}
		send(kit.ToggleEvent{N: n, Column: -1, On: true, Item: ref})
		require.True(t, g.pin)
		require.Nil(t, g.treeRef)

		send(kit.ToggleEvent{N: n, Column: 2, On: false, Item: ref})
		require.True(t, g.pin)
		require.Same(t, ref, g.treeRef)
		require.Equal(t, 2, g.treeCol)
		require.False(t, g.treeValue)

		send(kit.MoveEvent{N: n, From: 3, To: 4})
		send(kit.RenameEvent{N: n, Row: 1, Text: "two"})
		send(kit.ActivateEvent{N: n, Index: 1})
		send(kit.SubmitEvent{N: n, A: 1, B: 2})

		require.Equal(t, 3, g.moveFrom)
		require.Equal(t, 4, g.moveTo)
		require.Equal(t, 1, g.renameIndex)
		require.Equal(t, "two", g.renameText)

		require.Equal(t, 1, g.activate)
		require.InDelta(t, 1, g.submitA, 1e-9)
		require.InDelta(t, 2, g.submitB, 1e-9)
	})

	t.Run("view", func(t *testing.T) {
		n, send := dispatchTarget()
		var g struct {
			browse, view        int
			scrollOp            int
			scrollB             float64
			configureW, confH   int
			areaIndex, areaWhat int
			resizeSize          int
			resizeHidden        bool
		}
		core.On(n, core.Handlers{
			Browse:    func(*kit.Node) { g.browse++ },
			View:      func(*kit.Node) { g.view++ },
			Scroll:    func(_ *kit.Node, op int, amount float64) { g.scrollOp, g.scrollB = op, amount },
			Configure: func(_ *kit.Node, w, h int) { g.configureW, g.confH = w, h },
			Area:      func(_ *kit.Node, index, what int) { g.areaIndex, g.areaWhat = index, what },
			Resize:    func(_ *kit.Node, size int, hidden bool) { g.resizeSize, g.resizeHidden = size, hidden },
		})

		send(kit.BrowseEvent{N: n})
		send(kit.ViewEvent{N: n})
		send(kit.ScrollEvent{N: n, Mode: 2, Amount: 0.25})
		send(kit.ConfigureEvent{N: n, W: 300, H: 200})
		send(kit.AreaEvent{N: n, A: 1, B: 3})
		send(kit.ResizeEvent{N: n, Side: 240, Active: true})

		require.Equal(t, 1, g.browse)
		require.Equal(t, 1, g.view)
		require.Equal(t, 2, g.scrollOp)
		require.InDelta(t, 0.25, g.scrollB, 1e-9)

		require.Equal(t, 300, g.configureW)
		require.Equal(t, 200, g.confH)
		require.Equal(t, 1, g.areaIndex)
		require.Equal(t, 3, g.areaWhat)
		require.Equal(t, 240, g.resizeSize)
		require.True(t, g.resizeHidden)
	})

	t.Run("input", func(t *testing.T) {
		n, send := dispatchTarget()
		var g struct {
			gestureKind     int
			gestureAmount   float64
			keyText, keySym string
			keyMods         int
			wheelDelta      float64
			wheelMods       int
			keyReleaseSym   string
			keyReleaseMods  int
		}
		core.On(n, core.Handlers{
			Gesture: func(_ *kit.Node, kind int, amount float64) { g.gestureKind, g.gestureAmount = kind, amount },
			Key: func(_ *kit.Node, text, keysym string, mods int) {
				g.keyText, g.keySym, g.keyMods = text, keysym, mods
			},
			Wheel: func(_ *kit.Node, delta float64, mods int) { g.wheelDelta, g.wheelMods = delta, mods },
			KeyRelease: func(_ *kit.Node, keysym string, mods int) {
				g.keyReleaseSym, g.keyReleaseMods = keysym, mods
			},
		})

		send(kit.GestureEvent{N: n, Kind: kit.GestureRotate, Amount: 1.5})
		send(kit.WheelEvent{N: n, Delta: 2, Mods: 5})
		require.Equal(t, kit.GestureRotate, g.gestureKind)
		require.InDelta(t, 1.5, g.gestureAmount, 1e-9)
		require.InDelta(t, 2, g.wheelDelta, 1e-9)
		require.Equal(t, 5, g.wheelMods)

		send(kit.KeyEvent{N: n, Text: "x", Keysym: "x", Mods: kit.Ctrl, Down: true})
		require.Equal(t, "x", g.keyText)
		require.Equal(t, "x", g.keySym)
		require.Equal(t, kit.Ctrl, g.keyMods)
		require.Empty(t, g.keyReleaseSym)

		send(kit.KeyEvent{N: n, Keysym: "x", Mods: kit.Shift, Down: false})
		require.Equal(t, "x", g.keyReleaseSym)
		require.Equal(t, kit.Shift, g.keyReleaseMods)
		require.Equal(t, kit.Ctrl, g.keyMods)

		send(kit.KeyReleaseEvent{N: n, Keysym: "z", Mods: kit.Ctrl})
		require.Equal(t, "z", g.keyReleaseSym)
		require.Equal(t, kit.Ctrl, g.keyReleaseMods)
	})

	t.Run("pointer", func(t *testing.T) {
		n, send := dispatchTarget()
		var g struct {
			press            [4]int
			release          [4]int
			double           [4]int
			motionMods       int
			motionX, motionY int
			enter, leave     int
		}
		core.On(n, core.Handlers{
			Press: func(_ *kit.Node, mods, button, x, y int) {
				g.press = [4]int{mods, button, x, y}
			},
			Release: func(_ *kit.Node, mods, button, x, y int) {
				g.release = [4]int{mods, button, x, y}
			},
			Double: func(_ *kit.Node, mods, button, x, y int) {
				g.double = [4]int{mods, button, x, y}
			},
			Motion: func(_ *kit.Node, mods, x, y int) {
				g.motionMods, g.motionX, g.motionY = mods, x, y
			},
			Enter: func(_ *kit.Node, mods int) { g.enter = mods },
			Leave: func(_ *kit.Node, mods int) { g.leave = mods },
		})

		send(kit.PointerEvent{N: n, Kind: kit.EvPress, Mods: 1, Button: 8, X: 5, Y: 6})
		send(kit.PointerEvent{N: n, Kind: kit.EvRelease, Mods: 2, Button: 8, X: 7, Y: 8})
		send(kit.PointerEvent{N: n, Kind: kit.EvDouble, Mods: 4, Button: 1, X: 9, Y: 10})
		send(kit.PointerEvent{N: n, Kind: kit.EvMotion, Mods: 3, Button: 1, X: 11, Y: 12})
		send(kit.PointerEvent{N: n, Kind: kit.EvEnter, Mods: 2, Button: 1})
		send(kit.PointerEvent{N: n, Kind: kit.EvLeave, Mods: 1, Button: 1})

		require.Equal(t, [4]int{1, 8, 5, 6}, g.press)
		require.Equal(t, [4]int{2, 8, 7, 8}, g.release)
		require.Equal(t, [4]int{4, 1, 9, 10}, g.double)
		require.Equal(t, 3, g.motionMods)
		require.Equal(t, 11, g.motionX)
		require.Equal(t, 12, g.motionY)
		require.Equal(t, 2, g.enter)
		require.Equal(t, 1, g.leave)
	})
}

func TestDispatchChangeTogglePanelShape(t *testing.T) {
	root := kit.NewColumn().BaseWidget()
	ctx := coretest.Bind(root)
	n := kit.NewLabel().BaseWidget()
	root.Add(n)
	got := false
	core.On(n, core.Handlers{Toggle: func(v bool) { got = v }})
	ctx.Deliver(n, kit.ChangeEvent{N: n, A: 0})
	require.False(t, got)
	ctx.Deliver(n, kit.ChangeEvent{N: n, A: 1})
	require.True(t, got)
}

func TestDispatchCallRunsBoundFunction(t *testing.T) {
	root := kit.NewColumn().BaseWidget()
	ctx := coretest.Bind(root)
	n := kit.NewLabel().BaseWidget()
	root.Add(n)
	core.On(n, core.Handlers{Click: func() {}})
	calls := 0
	ctx.Bind("ctrl+s", func() { calls++ })
	ctx.Deliver(nil, kit.CallEvent{Fn: func() { calls++ }})
	require.Equal(t, 1, calls)
	// callables stay context-level even when emitted with a node
	ctx.Deliver(n, kit.CallEvent{N: n, Fn: func() { calls++ }})
	require.Equal(t, 2, calls)
	ctx.Key("", "s", kit.Ctrl)
	require.Equal(t, 3, calls)
}

func TestUnbindStopsDelivery(t *testing.T) {
	root := kit.NewColumn().BaseWidget()
	ctx := coretest.Bind(root)
	calls := 0
	core.On(root, core.Handlers{Click: func() { calls++ }})
	ctx.Deliver(root, kit.ClickEvent{N: root})
	require.Equal(t, 1, calls)
	core.Unbind(ctx)
	ctx.Deliver(root, kit.ClickEvent{N: root})
	require.Equal(t, 1, calls)
	core.Bind(ctx)
	ctx.Deliver(root, kit.ClickEvent{N: root})
	require.Equal(t, 2, calls)
}

func TestOnKeepsRefAndChainsRawHandler(t *testing.T) {
	root := kit.NewColumn().BaseWidget()
	ctx := coretest.Bind(root)
	n := kit.NewLabel().BaseWidget()
	root.Add(n)

	host := &struct{ name string }{"host"}
	n.SetRef(host)
	var raw, clicks int
	n.On = func(e kit.Event) {
		if e.EventKind() == kit.EvClick {
			raw++
		}
	}
	core.On(n, core.Handlers{Click: func() { clicks++ }})

	ctx.Deliver(n, kit.ClickEvent{N: n})
	require.Same(t, host, n.RefOf(), "the facade no longer takes the host slot")
	require.Equal(t, 1, clicks)
	require.Equal(t, 1, raw, "a raw-kit handler still runs")

	core.On(n, core.Handlers{Toggle: func(bool) {}}) // merge, do not chain twice
	ctx.Deliver(n, kit.ClickEvent{N: n})
	require.Equal(t, 2, clicks)
	require.Equal(t, 2, raw)
}
