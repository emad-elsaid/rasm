// Facade event wiring: menus.Bind, kit.Unbind, raw delivery and list callbacks.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package app_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/list"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/stretchr/testify/require"
)

func TestBindConfiguresContextMenu(t *testing.T) {
	ctx := kit.NewContext(column.New(column.Opt{}))
	defer ctx.Free()
	menu.Bind(ctx)
	require.NotNil(t, ctx.ContextMenuOpener)
	called := false
	ctx.ContextMenuOpener = func(*kit.Context, *kit.Base, []kit.MenuItem, string, string, int, int) *kit.Base {
		called = true

		return nil
	}
	menu.Bind(ctx)
	ctx.ContextMenuOpener(ctx, nil, nil, "", "", 0, 0)
	require.True(t, called)
}

func TestEventsEnableRawDelivery(t *testing.T) {
	root := column.New(column.Opt{})
	ctx := coretest.Bind(root)
	n := label.New("raw", label.Opt{Events: true, ViewEvents: true})
	plain := label.New("plain", label.Opt{})
	root.Add(n)
	root.Add(plain)
	require.NotZero(t, n.EventsEnabled())
	require.NotZero(t, n.ViewEventsEnabled())
	require.Zero(t, plain.EventsEnabled())

	keys, wheels, releases, presses, released := 0, 0, 0, 0, 0
	enters, leaves := 0, 0
	kit.On(n, kit.Handlers{
		Key:        func(_ kit.Widget, text, keysym string, mods int) { keys++ },
		Wheel:      func(_ kit.Widget, delta float64, mods int) { wheels++ },
		KeyRelease: func(_ kit.Widget, keysym string, mods int) { releases++ },
		Press:      func(_ kit.Widget, mods, button, x, y int) { presses++ },
		Release:    func(_ kit.Widget, mods, button, x, y int) { released++ },
		Enter:      func(_ kit.Widget, mods int) { enters++ },
		Leave:      func(_ kit.Widget, mods int) { leaves++ },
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
	root := column.New(column.Opt{})
	ctx := kit.NewContext(root)
	defer ctx.Free()
	calls := 0
	kit.On(root, kit.Handlers{Click: func() { calls++ }})
	menu.Bind(ctx)
	ctx.Deliver(root, kit.ClickEvent{N: root.BaseWidget()})
	require.Equal(t, 1, calls)
	kit.Unbind(ctx)
	ctx.Deliver(root, kit.ClickEvent{N: root.BaseWidget()})
	require.Equal(t, 1, calls)
	menu.Bind(ctx)
	ctx.Deliver(root, kit.ClickEvent{N: root.BaseWidget()})
	require.Equal(t, 2, calls)
}

func TestListViewFacadeDispatch(t *testing.T) {
	root := column.New(column.Opt{})
	ctx := coretest.Bind(root)
	defer ctx.Free()
	n := list.New([]string{"one", "two"}, 0, list.Opt{})
	root.Add(n)
	renamed, activated := "", -1
	kit.On(n, kit.Handlers{
		Rename: func(_ kit.Widget, index int, text string) {
			renamed = text
			require.Equal(t, 1, index)
		},
		Activate: func(_ kit.Widget, index int) { activated = index },
	})
	ctx.Deliver(n, kit.RenameEvent{N: n.BaseWidget(), Row: 1, Text: "two"})
	ctx.Deliver(n, kit.ActivateEvent{N: n.BaseWidget(), Index: 1})
	require.Equal(t, "two", renamed)
	require.Equal(t, 1, activated)
}
