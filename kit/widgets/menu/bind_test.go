// SPDX-License-Identifier: GPL-3.0-or-later

package menu_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/emad-elsaid/bui-go/kit/widgets/slider"
	"github.com/stretchr/testify/require"
)

type contextProvider struct{ kit.Base }

func (*contextProvider) ContextItems() []kit.MenuItem {
	items := make([]kit.MenuItem, 17)
	for i := range items {
		items[i] = kit.MenuItem{Text: "Action", Enabled: 1}
	}
	items[16].Text = "Last"

	return items
}

func TestBind(t *testing.T) {
	t.Run("AllProviderActions", func(t *testing.T) {
		root := &contextProvider{}
		kit.InitBase(root)
		ctx := kit.NewContext(root)
		defer ctx.Free()
		ctx.WinW, ctx.WinH = 400, 600
		menu.Bind(ctx)
		ctx.Deliver(root, kit.PointerEvent{N: &root.Base, Kind: kit.EvContextClick})
		require.Equal(t, 1, ctx.PopupCount())
		require.Equal(t, "Last", ctx.Popup(0).Widget.(*menu.Menu).RowText(16))
	})

	t.Run("StandaloneValueMenu", func(t *testing.T) {
		value := slider.New("Value", 0.5, slider.Opt{})
		ctx := kit.NewContext(column.New(column.Opt{}, value))
		defer ctx.Free()
		ctx.WinW, ctx.WinH = 400, 300
		ctx.Root.W, ctx.Root.H = ctx.WinW, ctx.WinH
		value.W, value.H = 120, 30
		kit.Bind(ctx)
		menu.Bind(ctx)
		ctx.ContextMenu(10, 15, 0)
		require.Equal(t, 1, ctx.PopupCount())
		require.Same(t, value.BaseWidget(), ctx.Popup(0).Parent)
		require.Equal(t, "Copy Value", ctx.Popup(0).Widget.(*menu.Menu).RowText(0))
		ctx.ClosePopups()
		ctx.ContextMenu(10, 15, kit.FromTouch)
		require.Equal(t, 1, ctx.PopupCount())
		require.Same(t, value.BaseWidget(), ctx.Popup(0).Parent)
	})

	t.Run("BindPreservesCustomContextClick", func(t *testing.T) {
		ctx := kit.NewContext(column.New(column.Opt{}))
		defer ctx.Free()
		calls := 0
		kit.BindEvent(ctx, kit.EvContextClick, func(kit.Event) { calls++ })
		menu.Bind(ctx)
		menu.Bind(ctx)
		ctx.Deliver(ctx.Root, kit.PointerEvent{N: ctx.Root, Kind: kit.EvContextClick})
		require.Equal(t, 1, calls)
	})
	t.Run("BindOnUnbind", func(t *testing.T) {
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
	})
}
