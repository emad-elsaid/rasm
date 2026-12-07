// Tests for the audit refinements: integer fields, eval_number, panel and
// tabs accessors, Replace, motion metadata and menu descriptions.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestIntInfersInteger(t *testing.T) {
	n := Int("Count", 5, NumberOpts{})
	require.Equal(t, "number", n.Type())
	require.InDelta(t, 5, n.Value, 1e-9)
	require.NotZero(t, n.Flags&kit.NFInteger)
	require.InDelta(t, 1, n.Step, 1e-9)
	require.Equal(t, 0, n.Precision)

	// explicit options still win
	n = Int("Count", 2, NumberOpts{Precision: Ptr(2), Step: Ptr(0.5)})
	require.InDelta(t, 0.5, n.Step, 1e-9)
	require.Equal(t, 2, n.Precision)
	require.NotZero(t, n.Flags&kit.NFInteger)

	// Num infers the flag from an int value, and not from a float
	n = Num("Count", 4, NumberOpts{})
	require.NotZero(t, n.Flags&kit.NFInteger)
	require.InDelta(t, 4, n.Value, 1e-9)
	n = Num("Amount", 0.4, NumberOpts{})
	require.Zero(t, n.Flags&kit.NFInteger)
	require.InDelta(t, 0.1, n.Step, 1e-9)
	require.Equal(t, 3, n.Precision)
}

func TestEvalNumber(t *testing.T) {
	v, ok := EvalNumber("2*pi")
	require.True(t, ok)
	require.InDelta(t, 6.283185, v, 1e-5)
	v, ok = EvalNumber("1/3 + 2^2")
	require.True(t, ok)
	require.InDelta(t, 1.0/3+4, v, 1e-9)
	_, ok = EvalNumber("not a number")
	require.False(t, ok)
	_, ok = EvalNumber("1/0")
	require.False(t, ok)
	_, ok = EvalNumber("sqrt(-1)")
	require.False(t, ok)
}

func TestPanelAccessors(t *testing.T) {
	p := Panel("Title", PanelOpts{Collapsed: true, Pinned: true},
		Label("body", LabelOpts{}))
	require.Equal(t, "Title", PanelTitle(p))
	require.True(t, PanelCollapsed(p))
	require.True(t, PanelPinned(p))

	TogglePanel(p)
	require.False(t, PanelCollapsed(p))
	SetPanelCollapsed(p, true)
	require.True(t, PanelCollapsed(p))
	SetPanelPinned(p, false)
	require.False(t, PanelPinned(p))

	require.Empty(t, PanelTitle(Label("x", LabelOpts{})))
	require.False(t, PanelCollapsed(nil))
	require.False(t, PanelPinned(nil))
}

func TestTabsAccessors(t *testing.T) {
	current := -1
	a, b := Column(StackOpts{}), Column(StackOpts{})
	tabs := Tabs([]Tab{{Title: "One", Page: a}, {Title: "Two", Page: b}},
		TabsOpts{Current: 0, OnChange: func(i int) { current = i }})
	require.Equal(t, 0, TabsCurrent(tabs))
	require.Equal(t, []string{"One", "Two"}, TabsTitles(tabs))

	TabsSelect(tabs, 1)
	require.Equal(t, 1, TabsCurrent(tabs))
	require.Equal(t, 1, current)
	TabsSelect(tabs, 1) // unchanged: no callback
	require.Equal(t, 1, current)
	TabsSelect(tabs, 5) // out of range
	require.Equal(t, 1, TabsCurrent(tabs))
	require.Equal(t, 1, current)
	require.Nil(t, TabsTitles(nil))
}

func TestReplace(t *testing.T) {
	parent := Column(StackOpts{})
	a, b, c := Label("a", LabelOpts{}), Label("b", LabelOpts{}), Label("c", LabelOpts{})
	d := Label("d", LabelOpts{})
	parent.Add(a)
	parent.Add(b)
	parent.Add(c)

	require.Nil(t, Replace(parent, d, Label("x", LabelOpts{})), "old is not a child")
	require.Nil(t, Replace(nil, a, d))

	require.Same(t, d, Replace(parent, b, d))
	require.Equal(t, []*kit.Node{a, d, c}, parent.Kids)

	// a node already in the tree moves here; the index is counted without it
	require.Same(t, c, Replace(parent, a, c))
	require.Equal(t, []*kit.Node{c, d}, parent.Kids)
	require.Same(t, parent, c.Parent)
}

func TestMotionMetadata(t *testing.T) {
	initial := map[string]any{"value": 0.0}
	animate := map[string]any{"value": 0.8}
	transition := map[string]any{"duration": "0.3s"}
	n := NumberSlider("Volume", 0.4, NumberOpts{Opts: Opts{
		Initial: initial, Animate: animate, Transition: transition,
	}})
	m := MotionOf(n)
	require.NotNil(t, m)
	require.Equal(t, 0.0, m.Initial["value"])
	require.Equal(t, 0.8, m.Animate["value"])
	require.Equal(t, "0.3s", m.Transition["duration"])

	// a component with callbacks keeps its motion metadata
	clicks := 0
	btn := Button("Go", ButtonOpts{
		Opts:    Opts{Initial: map[string]any{"weight": 0}},
		OnClick: func() { clicks++ },
	})
	require.NotNil(t, MotionOf(btn))
	Click(btn)
	require.Equal(t, 1, clicks)
	require.NotNil(t, MotionOf(btn))

	require.Nil(t, MotionOf(Label("plain", LabelOpts{})))
}

func TestMenuItemDescriptionAndPlainItems(t *testing.T) {
	it := MenuItem{Text: "New", Description: "Create a file"}
	require.Equal(t, "Create a file", it.Description)

	root := Column(StackOpts{})
	ctx := bind(root)
	ctx.Configure(200, 200)
	// menuSpecPick assigns Fn only to plain items without their own callback
	spec := menuSpecPick([]MenuItem{
		{Text: "Pick me"},
		{Text: "Quit", OnClick: func() {}},
		MenuSeparator(),
	}, func(text string) { require.Equal(t, "Pick me", text) })
	require.NotNil(t, spec[0].Fn)
	require.NotNil(t, spec[1].Fn)
	require.Nil(t, spec[2].Fn)
}
