// SPDX-License-Identifier: GPL-3.0-or-later
package core_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui/core"
	"github.com/stretchr/testify/require"
)

func TestFacadeLeavesUserAlone(t *testing.T) {
	click := func(n *kit.Node) { n.On(kit.ClickEvent{N: n}) }

	steps := map[string]func(n *kit.Node){
		"On":     func(n *kit.Node) { core.On(n, core.Handlers{Click: func() {}}) },
		"SetExt": func(n *kit.Node) { core.SetExt(n, "ext") },
		"Motion": func(n *kit.Node) { core.Opts{Initial: map[string]any{"value": 0.0}}.Apply(n) },
	}
	for name, step := range steps {
		t.Run(name+" before", func(t *testing.T) {
			n := kit.NewLabel().BaseWidget()
			n.User = "mine"
			step(n)
			require.Equal(t, "mine", n.User)
		})
		t.Run(name+" after", func(t *testing.T) {
			n := kit.NewLabel().BaseWidget()
			step(n)
			n.User = "mine"
			require.Equal(t, "mine", n.User)
			clicks := 0
			core.On(n, core.Handlers{Click: func() { clicks++ }})
			click(n)
			require.Equal(t, 1, clicks, "replacing User does not lose the callbacks")
			require.Equal(t, "mine", n.User)
		})
	}
	t.Run("ext and callbacks survive User", func(t *testing.T) {
		n := kit.NewLabel().BaseWidget()
		core.SetExt(n, "ext")
		clicks := 0
		core.On(n, core.Handlers{Click: func() { clicks++ }})
		n.User = 42
		require.Equal(t, "ext", core.Ext(n))
		require.NotNil(t, core.Callbacks(n).Click)
		click(n)
		require.Equal(t, 1, clicks)
	})
}

func TestRepeatedAttachDoesNotStackDispatchers(t *testing.T) {
	n := kit.NewLabel().BaseWidget()
	raw, clicks, changes := 0, 0, 0
	n.On = func(e kit.Event) { raw++ }
	core.On(n, core.Handlers{Click: func() { clicks++ }})
	n.User = "replaced"
	core.On(n, core.Handlers{Change: func(*kit.Node) { changes++ }})
	n.User = nil
	core.SetExt(n, 1)
	core.On(n, core.Handlers{Click: func() { clicks++ }})
	n.On(kit.ClickEvent{N: n})
	require.Equal(t, 1, raw, "the raw handler is chained once")
	require.Equal(t, 1, clicks)
	n.On(kit.ChangeEvent{N: n})
	require.Equal(t, 2, raw)
	require.Equal(t, 1, changes)
}

func TestBindComposesWithExistingContextHandler(t *testing.T) {
	ctx := kit.NewContext(kit.NewColumn())
	defer ctx.Free()
	var order []string
	ctx.On = func(e kit.Event) { order = append(order, "caller") }
	core.Bind(ctx)
	ctx.On(kit.CallEvent{Fn: func() { order = append(order, "call") }})
	require.Equal(t, []string{"call", "caller"}, order, "facade first, caller after")

	core.Bind(ctx) // a second Bind must not wrap again
	order = nil
	ctx.On(kit.CallEvent{Fn: func() { order = append(order, "call") }})
	require.Equal(t, []string{"call", "caller"}, order)

	core.Unbind(ctx)
	require.False(t, ctx.Events)
	order = nil
	ctx.On(kit.CallEvent{Fn: func() { order = append(order, "call") }})
	require.Equal(t, []string{"caller"}, order, "Unbind restores the caller's handler")

	core.Unbind(ctx) // repeat is harmless
	order = nil
	ctx.On(kit.CallEvent{})
	require.Equal(t, []string{"caller"}, order)
}

func TestUnbindKeepsHandlerSetAfterBind(t *testing.T) {
	ctx := kit.NewContext(kit.NewColumn())
	defer ctx.Free()
	core.Bind(ctx)
	later := 0
	ctx.On = func(kit.Event) { later++ }
	core.Unbind(ctx)
	ctx.On(kit.CallEvent{})
	require.Equal(t, 1, later)

	core.Bind(ctx)
	core.Unbind(ctx)
	require.NotNil(t, ctx.On, "the handler set after Bind is what Unbind leaves")
}

func TestUnbindWithoutHandlerRestoresNil(t *testing.T) {
	ctx := kit.NewContext(kit.NewColumn())
	defer ctx.Free()
	was := ctx.On
	core.Bind(ctx)
	core.Unbind(ctx)
	require.Equal(t, was == nil, ctx.On == nil)
}
