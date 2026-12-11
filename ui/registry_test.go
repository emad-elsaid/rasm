// Tests for the per-component class registry: constructors, nested
// composites and the App root.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
	"github.com/emad-elsaid/bui-go/ui/core/coretest"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

// markerBehaviour gives a replaced class a name and no drawing hooks.
type markerBehaviour struct{ name string }

func (m markerBehaviour) ClassName() string { return m.name }

func markerRegistry(t *testing.T) (*kit.Registry, *kit.Class, *kit.Class) {
	t.Helper()
	reg := kit.DefaultRegistry().Clone()
	button := kit.NewClass(markerBehaviour{"button"}, kit.ClassMeta{Name: "button"})
	column := kit.NewClass(markerBehaviour{"column"}, kit.ClassMeta{Name: "column"})
	reg.Register(button)
	reg.Register(column)
	return reg, button, column
}

func TestRegistryControlsConstructors(t *testing.T) {
	reg, button, column := markerRegistry(t)

	b := Button("ok", ButtonOpts{Opts: Opts{Registry: reg}})
	require.NotNil(t, b)
	require.Same(t, button, b.Class)
	require.Equal(t, "button", b.Type())

	c := Column(StackOpts{Opts: Opts{Registry: reg}}, b)
	require.NotNil(t, c)
	require.Same(t, column, c.Class)
	require.Equal(t, "column", c.Type())

	require.Equal(t, "ok", b.Text)
	require.Same(t, b, c.Kids[0])
}

func TestRegistryPropagatesToCompositeChildren(t *testing.T) {
	reg, button, column := markerRegistry(t)

	ramp := ColorRamp(nil, ColorRampOpts{StackOpts: StackOpts{Opts: Opts{Registry: reg}}})
	require.NotNil(t, ramp)
	require.Same(t, column, ramp.Class)
	require.Same(t, button, coretest.FindDescendant(ramp, "button").Class)

	tabs := Tabs([]Tab{{Title: "one"}}, TabsOpts{Opts: Opts{Registry: reg}})
	require.NotNil(t, tabs)
	require.Same(t, column, tabs.Kids[0].Class, "the empty page uses the registry")
}

func TestMissingRegistryClassPanics(t *testing.T) {
	require.PanicsWithValue(t, `ui: class "button" missing from registry: import github.com/emad-elsaid/bui-go/builtin or register the plugin`, func() {
		Button("ok", ButtonOpts{Opts: Opts{Registry: kit.NewRegistry()}})
	})
	require.PanicsWithValue(t, `ui: class "column" missing from registry: import github.com/emad-elsaid/bui-go/builtin or register the plugin`, func() {
		Column(StackOpts{Opts: Opts{Registry: kit.NewRegistry()}})
	})
}

func TestNilRegistryUsesDefault(t *testing.T) {
	b := Button("ok", ButtonOpts{})
	require.NotNil(t, b)
	require.Same(t, kit.ClassFind("button"), b.Class)

	c := Column(StackOpts{})
	require.NotNil(t, c)
	require.Same(t, kit.ClassFind("column"), c.Class)

	app := NewApp("Default", [2]int{320, 240}, AppOpts{})
	defer app.Close()
	require.Same(t, kit.ClassFind("column"), app.Root.Class)
	require.Same(t, kit.DefaultRegistry(), app.Registry)
	require.Same(t, kit.DefaultRegistry(), app.Ctx.Registry)
}

func TestAppRegistryBuildsRoot(t *testing.T) {
	reg, _, column := markerRegistry(t)

	app := NewApp("Registry", [2]int{320, 240}, AppOpts{Registry: reg})
	defer app.Close()
	require.Same(t, column, app.Root.Class)
	require.Same(t, reg, app.Registry)
	require.Same(t, reg, app.Ctx.Registry)
}
