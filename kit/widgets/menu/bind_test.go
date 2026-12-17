// SPDX-License-Identifier: GPL-3.0-or-later

package menu_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/stretchr/testify/require"
)

func TestBind(t *testing.T) {
	t.Run("BindConfiguresContextMenu", func(t *testing.T) {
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
