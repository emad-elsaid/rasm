// SPDX-License-Identifier: GPL-3.0-or-later
package kit_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/stretchr/testify/require"
)

func TestRepeatedAttachDoesNotStackDispatchers(t *testing.T) {
	n := label.New("", label.Opt{}).BaseWidget()
	raw, clicks, changes := 0, 0, 0
	n.On = func(e kit.Event) { raw++ }
	kit.On(n, kit.Handlers{Click: func() { clicks++ }})

	kit.On(n, kit.Handlers{Change: func(kit.Widget) { changes++ }})

	kit.On(n, kit.Handlers{Click: func() { clicks++ }})
	n.On(kit.ClickEvent{N: n})
	require.Equal(t, 1, raw, "the raw handler is chained once")
	require.Equal(t, 1, clicks)
	n.On(kit.ChangeEvent{N: n})
	require.Equal(t, 2, raw)
	require.Equal(t, 1, changes)
}

func TestBindComposesWithExistingContextHandler(t *testing.T) {
	ctx := kit.NewContext(column.New(column.Opt{}))
	defer ctx.Free()
	var order []string
	ctx.On = func(e kit.Event) { order = append(order, "caller") }
	menu.Bind(ctx)
	ctx.On(kit.CallEvent{Fn: func() { order = append(order, "call") }})
	require.Equal(t, []string{"call", "caller"}, order, "dispatcher first, caller after")

	menu.Bind(ctx) // a second Bind must not wrap again
	order = nil
	ctx.On(kit.CallEvent{Fn: func() { order = append(order, "call") }})
	require.Equal(t, []string{"call", "caller"}, order)

	kit.Unbind(ctx)
	require.False(t, ctx.Events)
	order = nil
	ctx.On(kit.CallEvent{Fn: func() { order = append(order, "call") }})
	require.Equal(t, []string{"caller"}, order, "Unbind restores the caller's handler")

	kit.Unbind(ctx) // repeat is harmless
	order = nil
	ctx.On(kit.CallEvent{})
	require.Equal(t, []string{"caller"}, order)
}

func TestUnbindKeepsHandlerSetAfterBind(t *testing.T) {
	ctx := kit.NewContext(column.New(column.Opt{}))
	defer ctx.Free()
	menu.Bind(ctx)
	later := 0
	ctx.On = func(kit.Event) { later++ }
	kit.Unbind(ctx)
	ctx.On(kit.CallEvent{})
	require.Equal(t, 1, later)

	menu.Bind(ctx)
	kit.Unbind(ctx)
	require.NotNil(t, ctx.On, "the handler set after Bind is what Unbind leaves")
}

func TestUnbindWithoutHandlerRestoresNil(t *testing.T) {
	ctx := kit.NewContext(column.New(column.Opt{}))
	defer ctx.Free()
	was := ctx.On
	menu.Bind(ctx)
	kit.Unbind(ctx)
	require.Equal(t, was == nil, ctx.On == nil)
}
