// Facade event wiring: Bind, Unbind, raw delivery and list callbacks.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
	"testing"

	"github.com/emad-elsaid/bui-go/ui/core/coretest"
	"github.com/emad-elsaid/bui-go/ui/views"
	"github.com/emad-elsaid/bui-go/ui/widgets"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestBindConfiguresContextMenu(t *testing.T) {
	ctx := kit.NewContext(kit.NewColumn())
	defer ctx.Free()
	Bind(ctx)
	require.NotNil(t, ctx.ContextMenuOpener)
	called := false
	ctx.ContextMenuOpener = func(*kit.Context, *kit.Node, []kit.MenuItem, string, string, int, int) *kit.Node {
		called = true
		return nil
	}
	Bind(ctx)
	ctx.ContextMenuOpener(ctx, nil, nil, "", "", 0, 0)
	require.True(t, called)
}

func TestEventsEnableRawDelivery(t *testing.T) {
	root := Column()
	ctx := coretest.Bind(root)
	n := widgets.Label("raw", widgets.LabelOpts{Opts: Opts{Events: true, ViewEvents: true}})
	plain := widgets.Label("plain", widgets.LabelOpts{})
	root.Add(n)
	root.Add(plain)
	require.NotZero(t, n.Flags&kit.NFEvents)
	require.NotZero(t, n.Flags&kit.NFViewEvents)
	require.Zero(t, plain.Flags&kit.NFEvents)

	keys, wheels, releases, presses, released := 0, 0, 0, 0, 0
	enters, leaves := 0, 0
	On(n, Handlers{
		Key:        func(_ *kit.Node, text, keysym string, mods int) { keys++ },
		Wheel:      func(_ *kit.Node, delta float64, mods int) { wheels++ },
		KeyRelease: func(_ *kit.Node, keysym string, mods int) { releases++ },
		Press:      func(_ *kit.Node, mods, button, x, y int) { presses++ },
		Release:    func(_ *kit.Node, mods, button, x, y int) { released++ },
		Enter:      func(_ *kit.Node, mods int) { enters++ },
		Leave:      func(_ *kit.Node, mods int) { leaves++ },
	})
	ctx.Configure(240, 160)
	x, y := n.X+n.W/2, n.Y+n.H/2
	ctx.Motion(x, y, 0)
	ctx.Key("a", "a", 0)
	ctx.Wheel(x, y, 1, 0)
	ctx.KeyRelease("a", 0)
	ctx.Press(x, y, 0)
	ctx.Release(x, y, 0)
	require.Equal(t, 1, keys)
	require.Equal(t, 1, wheels)
	require.Equal(t, 1, releases)
	require.Equal(t, 1, presses)
	require.Equal(t, 1, released)
	require.Equal(t, 1, enters)

	ctx.Motion(plain.X+plain.W/2, plain.Y+plain.H/2, 0)
	require.Equal(t, 1, leaves)
	ctx.Key("b", "b", 0)
	require.Equal(t, 1, keys, "a node without Events gets no raw key")
}

func TestBindOnUnbind(t *testing.T) {
	root := Column()
	ctx := kit.NewContext(root)
	defer ctx.Free()
	calls := 0
	On(root, Handlers{Click: func() { calls++ }})
	Bind(ctx)
	ctx.Deliver(root, kit.ClickEvent{N: root})
	require.Equal(t, 1, calls)
	Unbind(ctx)
	ctx.Deliver(root, kit.ClickEvent{N: root})
	require.Equal(t, 1, calls)
	Bind(ctx)
	ctx.Deliver(root, kit.ClickEvent{N: root})
	require.Equal(t, 2, calls)
}

func TestListViewFacadeDispatch(t *testing.T) {
	root := Column()
	ctx := coretest.Bind(root)
	defer ctx.Free()
	n := views.ListView([]string{"one", "two"}, 0, views.ListViewOpts{})
	root.Add(n)
	renamed, activated := "", -1
	On(n, Handlers{
		Rename:   func(_ *kit.Node, index int, text string) { renamed = text; require.Equal(t, 1, index) },
		Activate: func(_ *kit.Node, index int) { activated = index },
	})
	ctx.Deliver(n, kit.RenameEvent{N: n, Row: 1, Text: "two"})
	ctx.Deliver(n, kit.ActivateEvent{N: n, Index: 1})
	require.Equal(t, "two", renamed)
	require.Equal(t, 1, activated)
}
