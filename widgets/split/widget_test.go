// SPDX-License-Identifier: GPL-3.0-or-later

package split

import (
	"slices"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

type editor struct {
	Split

	Left, Right button.Button
	inits       int
	rejected    *rasm.Base
}

type resizingPane struct {
	rasm.Base
}

func (e *editor) Init() {
	e.inits++

	e.InitFor(e, &e.Left, &e.Right)
}

func (e *editor) Accept(child *rasm.Base) bool {
	if !e.Enabled() {
		e.rejected = child

		return false
	}

	return child.Enabled()
}

func (p *resizingPane) Init() {
	rasm.InitBase(p)

	if owner, ok := p.ParentWidget().(interface{ SetResizable(on bool) }); ok {
		owner.SetResizable(true)
	}
}

func TestSplit_Init(t *testing.T) {
	t.Run("Initialization inputs yield to live children", func(t *testing.T) {
		left, right := &text.Text{String: "A"}, &text.Text{String: "B"}
		w := Split{Left: left, Right: right, Resizable: true}
		w.Init()

		s := coretest.New(&w, 410, 100)
		defer s.Close()

		require.Nil(t, w.Left)
		require.Nil(t, w.Right)
		require.True(t, w.Resizable)
		require.Same(t, &w, left.ParentWidget())
		require.Same(t, &w, right.ParentWidget())

		grip := w.Divider()
		require.NotNil(t, grip)
		w.Init()
		s.Frame()
		require.Same(t, grip, w.Child(1))

		w.SetResizable(false)
		require.False(t, w.Resizable)
		require.Nil(t, w.Divider())
		require.Same(t, left, w.Child(0))
		require.Same(t, right, w.Child(1))
	})

	t.Run("Resizable before adding panes", func(t *testing.T) {
		w := Split{Resizable: true, Spacing: 12}
		w.Init()

		require.False(t, w.Add(w.Divider()))

		left, right := rasm.Init(&text.Text{String: "A"}), rasm.Init(&text.Text{String: "B"})
		w.Add(left)
		w.Add(right)
		require.Same(t, left, w.Child(0))
		require.Same(t, w.Divider(), w.Child(1))
		require.Same(t, right, w.Child(2))

		s := coretest.New(&w, 412, 100)
		defer s.Close()

		require.Equal(t, 12, w.Divider().Box().W)
		w.SetResizable(false)
		s.Frame()
		require.Equal(t, 12, right.Box().X-left.Box().X-left.Box().W)
	})

	for name, tc := range map[string]struct {
		initial, factor float32
	}{
		"default":      {0, 0.4},
		"left closed":  {CollapseLeft, 0},
		"right closed": {1, 1},
	} {
		t.Run(name, func(t *testing.T) {
			w := Split{InitialRatio: tc.initial}
			w.Init()
			w.Add(rasm.Init(&text.Text{String: "A"}))
			w.Add(rasm.Init(&text.Text{String: "B"}))
			w.Init()

			s := coretest.New(&w, 408, 100)

			defer s.Close()

			require.Same(t, &w, w.Widget())
			require.InDelta(t, tc.factor, w.Factor(), 1e-6)
			require.Equal(t, 2, w.ChildCount())
		})
	}

	t.Run("initial controls", func(t *testing.T) {
		left, right := rasm.Init(&text.Text{String: "l"}), rasm.Init(&text.Text{String: "r"})
		w := rasm.Init(&Split{Left: left, Right: right, InitialRatio: 0.3})
		require.Equal(t, "split", w.Type())
		require.InDelta(t, 0.3, w.Factor(), 1e-6)
		require.InDelta(t, 0.3, w.Item(left).Grow, 1e-6)
		require.InDelta(t, 0.7, w.Item(right).Grow, 1e-6)
		w.SetSplit(0.8)
		require.InDelta(t, 0.8, w.Item(left).Grow, 1e-6)
		require.InDelta(t, 0.2, w.Item(right).Grow, 1e-6)

		left2, right2 := rasm.Init(&text.Text{String: "l"}), rasm.Init(&text.Text{String: "r"})
		sp2 := rasm.Init(&Split{Left: left2, Right: right2})
		require.InDelta(t, 0.4, sp2.Item(left2).Grow, 1e-6)
	})
}

func TestSplit_InitFor(t *testing.T) {
	t.Run("Left pane requests a divider during initialization", func(t *testing.T) {
		ui := &struct {
			Split

			left  resizingPane
			right text.Text
		}{}

		require.NotPanics(t, func() { ui.InitFor(ui, &ui.left, &ui.right) })

		s := coretest.New(ui, 410, 100)
		defer s.Close()

		s.Frame()
		require.NotNil(t, ui.Divider())
		require.Same(t, ui, ui.right.ParentWidget())
		require.Equal(t, []rasm.Widget{&ui.left, ui.Divider(), &ui.right}, slices.Collect(ui.Children()))
	})

	t.Run("Fixed panes stay owned as the divider comes and goes", func(t *testing.T) {
		ui := &editor{}
		root := rasm.Init(&column.Column{Content: []rasm.Widget{ui}})
		s := coretest.New(root, 410, 100)

		defer s.Close()

		root.Remove(ui)
		require.True(t, root.Add(ui))
		require.Equal(t, 1, ui.inits)
		require.Same(t, ui, ui.Widget())
		require.Same(t, &ui.Left.Text, ui.Left.Child(0))

		require.False(t, root.Add(&ui.Left))
		require.False(t, ui.Flex.AddAt(&text.Text{}, 1))
		require.False(t, ui.Move(&ui.Right, 0))
		ui.Remove(&ui.Left)
		ui.Flex.Remove(&ui.Right)
		require.Same(t, ui, ui.Left.ParentWidget())
		require.Same(t, ui, ui.Right.ParentWidget())

		ui.Resizable = true
		ui.Relayout()
		s.Frame()

		grip := ui.Divider()
		require.NotNil(t, grip)
		require.Same(t, ui, grip.ParentWidget())
		require.Equal(t, []rasm.Widget{&ui.Left, grip, &ui.Right}, slices.Collect(ui.Children()))
		require.False(t, root.Add(grip))
		require.Nil(t, rasm.Replace(ui, &ui.Right, &text.Text{}))
		ui.Flex.Remove(grip)
		require.Same(t, &grip.Base, ui.ChildBase(1))

		ui.Resizable = false
		ui.Relayout()
		s.Frame()
		require.Nil(t, grip.Parent())
		require.Equal(t, []rasm.Widget{&ui.Left, &ui.Right}, slices.Collect(ui.Children()))
		require.Same(t, &ui.Right, ui.Base.Child(1))
	})

	ui := editor{
		InitialRatio: 0.6, Padding: 4,
		Left:  button.Button{String: "Previous"},
		Right: button.Button{String: "Next"},
	}
	ui.Init()

	s := coretest.New(&ui, 408, 100)
	defer s.Close()

	require.Same(t, &ui, ui.Widget())
	require.Same(t, &ui, ui.Left.ParentWidget())
	require.Same(t, &ui, ui.Right.ParentWidget())
	require.Equal(t, "Previous", ui.Left.TextValue())
	require.Equal(t, "Next", ui.Right.TextValue())
	require.False(t, ui.ReplacePane(&ui.Left, rasm.Init(&text.Text{String: "Other"})))
	require.Equal(t, 2, ui.ChildCount())
	require.Nil(t, ui.Divider())
	require.Equal(t, 4, ui.Left.Box().X)

	ui.SetResizable(true)
	require.True(t, ui.Resizable)

	grip := ui.Divider()
	ui.Init()
	ui.SetResizable(true)
	require.Same(t, grip, ui.Divider())
	require.Equal(t, 3, ui.ChildCount())
	require.Same(t, &ui.Left, ui.Child(0))
	require.Same(t, grip, ui.Child(1))
	require.Same(t, &ui.Right, ui.Child(2))
	require.Nil(t, ui.Child(3))

	s.Frame()
	require.Equal(t, s.Ctx.Unit()/2, grip.Box().W)
	require.Equal(t, 234, ui.Left.Box().W)
	require.Same(t, &grip.Base, s.Ctx.HitAt(grip.Box().X+1, 25))

	ui.SetResizable(false)
	require.Equal(t, 2, ui.ChildCount())
	require.Same(t, &ui.Left, ui.Child(0))
	require.Same(t, &ui.Right, ui.Child(1))
	require.Nil(t, ui.Child(2))
	s.Frame()
	require.InDelta(t, s.Ctx.RD.SpaceX(), ui.Right.Box().LayoutRect.Xmin-ui.Left.Box().LayoutRect.Xmax, 0.001)
}

func TestSplit_SetResizable(t *testing.T) {
	t.Run("Cancel a grabbed divider borrowed by a popup", func(t *testing.T) {
		w := &Split{Left: &text.Text{}, Right: &text.Text{}, Resizable: true, InitialRatio: 0.5}
		s := coretest.New(w, 1010, 100)

		defer s.Close()

		s.Press(505, 40, 0)
		s.Motion(605, 40, 0)
		require.InDelta(t, 0.6, w.Factor(), 1e-6)

		grip := w.Divider()
		panel := &popoverpanel.PopoverPanel{Owner: &w.Base, Body: &grip.Base}
		s.Ctx.Popups.Open(panel, w, nil)
		require.Same(t, &panel.Base, grip.Parent())
		require.Same(t, &grip.Base, s.Ctx.Grab)

		w.SetResizable(false)
		require.InDelta(t, 0.5, w.Factor(), 1e-6)
		require.Nil(t, s.Ctx.Grab)
		require.Nil(t, grip.Parent())
		require.Nil(t, w.Divider())
	})

	t.Run("Host cancels resize during the first pane update", func(t *testing.T) {
		left, right := &text.Text{}, &text.Text{}
		w := rasm.Init(&Split{Left: left, Right: right, Resizable: true, InitialRatio: 0.5})
		s := coretest.New(w, 1010, 100)

		defer s.Close()

		s.Press(505, 40, 0)

		cancelled := false

		s.Ctx.SetHost(rasm.HostFuncs{RequestFunc: func() {
			if !cancelled && w.Item(left).Grow > 0.5 {
				cancelled = true

				w.SetResizable(false)
			}
		}})
		s.Motion(605, 40, 0)
		s.Release(605, 40, 0)
		s.Frame()

		require.True(t, cancelled)
		require.Nil(t, w.Divider())
		require.Nil(t, s.Ctx.Grab)
		require.InDelta(t, 0.5, w.Factor(), 1e-6)
		require.Equal(t, left.Box().W, right.Box().W)
	})

	t.Run("A disabled owner can reject a divider before attachment", func(t *testing.T) {
		ui := &editor{}
		s := coretest.New(ui, 410, 100)

		defer s.Close()

		ui.SetEnabled(false)
		ui.SetResizable(true)

		first := ui.rejected
		require.NotNil(t, first)
		require.True(t, first.Enabled())
		ui.Relayout()
		s.Frame()
		require.Same(t, first, ui.rejected)
		require.Nil(t, ui.Divider())
		require.Equal(t, 2, ui.ChildCount())
		require.Equal(t, int(s.Ctx.RD.SpaceX()), ui.Right.Box().X-ui.Left.Box().X-ui.Left.Box().W)

		ui.SetEnabled(true)
		ui.Relayout()
		s.Frame()
		require.NotNil(t, ui.Divider())
		require.Same(t, first, &ui.Divider().Base)
	})

	t.Run("Host removes the divider during drag cancellation", func(t *testing.T) {
		w := rasm.Init(&Split{
			Left:         rasm.Init(&text.Text{String: "A"}),
			Right:        rasm.Init(&text.Text{String: "B"}),
			Resizable:    true,
			InitialRatio: 0.5,
		})
		s := coretest.New(w, 1010, 100)

		defer s.Close()

		s.Press(505, 40, 0)
		s.Motion(605, 40, 0)
		require.InDelta(t, 0.6, w.Factor(), 1e-6)

		reentered := false

		s.Ctx.SetHost(rasm.HostFuncs{RequestFunc: func() {
			if !reentered {
				reentered = true

				w.SetResizable(false)
			}
		}})

		require.NotPanics(t, func() { w.SetResizable(false) })
		require.True(t, reentered)
		require.Nil(t, w.Divider())
		require.Nil(t, s.Ctx.Grab)
		require.InDelta(t, 0.5, w.Factor(), 1e-6)
	})

	t.Run("Explicit unit spacing survives toggling", func(t *testing.T) {
		left, right := rasm.Init(&text.Text{String: "A"}), rasm.Init(&text.Text{String: "B"})
		w := rasm.Init(&Split{Left: left, Right: right})
		w.SetSpacingUnits(2)

		s := coretest.New(w, 440, 100)
		defer s.Close()

		for _, on := range []bool{false, true, false} {
			w.SetResizable(on)
			s.Frame()
			require.Equal(t, 2*s.Ctx.Unit(), right.Box().X-left.Box().X-left.Box().W)
		}
	})

	t.Run("Detached split forgets a drag before remount", func(t *testing.T) {
		w := rasm.Init(&Split{
			Left:         rasm.Init(&text.Text{String: "A"}),
			Right:        rasm.Init(&text.Text{String: "B"}),
			Resizable:    true,
			InitialRatio: 0.5,
		})
		root := rasm.Init(&column.Column{Content: []rasm.Widget{w}})
		s := coretest.New(root, 1010, 100)

		defer s.Close()

		s.Press(505, 10, 0)
		s.Motion(605, 10, 0)
		require.InDelta(t, 0.6, w.Factor(), 1e-6)
		root.Remove(w)
		require.Nil(t, s.Ctx.Grab)

		root.Add(w)
		s.Frame()
		w.SetSplit(0.8)
		w.SetResizable(false)
		require.InDelta(t, 0.8, w.Factor(), 1e-6)
	})

	t.Run("Cancel the grabbed divider before removing it", func(t *testing.T) {
		left, right := rasm.Init(&text.Text{String: "A"}), rasm.Init(&text.Text{String: "B"})
		w := rasm.Init(&Split{Left: left, Right: right, Resizable: true, Spacing: 10})
		w.SetSplit(0.5)

		s := coretest.New(w, 1010, 100)
		defer s.Close()

		frame := s.Frame()
		grip := w.Divider()
		pixel := coretest.Pixel(frame, 505, 40)

		s.Press(505, 40, 0)
		s.Motion(605, 40, 0)
		require.Same(t, &grip.Base, s.Ctx.Grab)
		require.InDelta(t, 0.6, w.Factor(), 1e-6)
		require.Equal(t, input.CursorEW, s.Ctx.Cursor)

		w.SetResizable(false)
		require.InDelta(t, 0.5, w.Factor(), 1e-6)
		require.Nil(t, grip.Parent())
		require.Nil(t, s.Ctx.Grab)
		require.Equal(t, input.CursorDefault, s.Ctx.Cursor)
		require.Nil(t, w.Divider())
		s.Release(605, 40, 0)
		require.InDelta(t, 0.5, w.Factor(), 1e-6)

		_, err := s.Ctx.Render(frame, 1010, 100, false)
		require.NoError(t, err)
		require.NotEqual(t, pixel, coretest.Pixel(frame, 505, 40))
		require.Equal(t, s.Frame().Pixels(), frame.Pixels())

		w.SetResizable(true)
		s.Frame()
		s.Click(505, 40, 0)
		s.Click(505, 40, 0)
		require.InDelta(t, 0.4, w.Factor(), 1e-6)
	})
}

func TestSplit_Add(t *testing.T) {
	for _, action := range []string{"Add", "Init"} {
		t.Run(action+" reserves the last pane slot during detachment", func(t *testing.T) {
			left, next, other := &text.Text{}, &text.Text{}, &text.Text{}
			w := &Split{Left: left}
			root := &column.Column{Content: []rasm.Widget{next}}
			s := coretest.New(root, 410, 100)

			defer s.Close()

			attempted, added := false, false

			s.Ctx.SetHost(rasm.HostFuncs{RequestFunc: func() {
				if next.Detaching() && !attempted {
					attempted = true
					added = w.Add(other)
				}
			}})

			if action == "Init" {
				w.Right = next
			}

			require.True(t, root.Add(w))

			if action == "Add" {
				require.True(t, w.Add(next))
			}

			require.True(t, attempted)
			require.Equal(t, 2, w.ChildCount())
			require.False(t, added)
			require.Nil(t, other.Parent())
			require.Same(t, next, w.Child(1))
		})
	}

	w := rasm.Init(&Split{Left: &text.Text{String: "A"}, Right: &text.Text{String: "B"}, Resizable: true})
	extra := &text.Text{String: "C"}
	parent := rasm.Init(&column.Column{Content: []rasm.Widget{extra}})
	require.False(t, w.Add(extra))
	require.False(t, w.AddAt(extra, 0))
	require.Same(t, parent, extra.ParentWidget())
	require.Equal(t, 3, w.ChildCount())
}

func TestSplit_Move(t *testing.T) {
	t.Run("Changing the split while a pane is borrowed then moving its sibling", func(t *testing.T) {
		left, right := &text.Text{}, &text.Text{}
		w := rasm.Init(&Split{Left: left, Right: right, Resizable: true})
		s := coretest.New(w, 410, 100)

		defer s.Close()

		s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &w.Base, Body: &left.Base}, w, nil)
		w.SetSplit(0.25)
		require.True(t, w.Move(right, 0))
		require.Same(t, s.Ctx.Popups.At(0), left.Parent())
		s.Ctx.Popups.CloseAll()
		s.Frame()
		require.Equal(t, 300, right.Box().W)
		require.Equal(t, 100, left.Box().W)
	})

	t.Run("Move after adding the second pane before layout", func(t *testing.T) {
		w := &Split{InitialRatio: 0.25}
		s := coretest.New(w, 408, 100)

		defer s.Close()

		left, right := &text.Text{}, &text.Text{}
		require.True(t, w.Add(left))
		require.True(t, w.Add(right))
		require.True(t, w.Move(right, 0))
		s.Frame()
		require.Equal(t, 300, right.Box().W)
		require.Equal(t, 100, left.Box().W)
	})

	t.Run("Dynamic panes keep their weights and focus around the divider", func(t *testing.T) {
		left, right := &textfield.TextField{Text: "Edit"}, &text.Text{}
		w := rasm.Init(&Split{Left: left, Right: right, Resizable: true, InitialRatio: 0.25})
		s := coretest.New(w, 410, 100)

		defer s.Close()

		s.Click(10, 10, 0)

		grip := w.Divider()
		require.False(t, w.Move(grip, 0))
		require.False(t, w.Move(left, 1))
		require.True(t, w.Move(left, 2))
		s.Frame()

		require.Same(t, &left.Base, s.Focus())
		require.Same(t, grip, w.Child(1))
		require.Same(t, right, w.Child(0))
		require.Equal(t, 100, left.Box().W)
		require.Equal(t, right.Box().X+right.Box().W, grip.Box().X)

		require.True(t, w.Move(left, 0))
		require.Same(t, left, w.Child(0))
		require.Same(t, grip, w.Child(1))
		require.Same(t, right, w.Child(2))
	})
}

func TestSplit_Detach(t *testing.T) {
	t.Run("Remove a sibling while the other pane is borrowed", func(t *testing.T) {
		left, right := &text.Text{}, &text.Text{}
		w := rasm.Init(&Split{Left: left, Right: right, Resizable: true})
		w.SetItem(left, flex.Portion(3))
		w.SetItem(right, flex.Portion(1))

		s := coretest.New(w, 410, 100)
		defer s.Close()

		s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &w.Base, Body: &left.Base}, w, nil)
		w.Remove(right)
		require.Same(t, s.Ctx.Popups.At(0), left.Parent())
		s.Ctx.Popups.CloseAll()
		require.True(t, w.Add(right))
		s.Frame()
		require.InDelta(t, 0.75, w.Factor(), 1e-6)
		require.Equal(t, 300, left.Box().W)
	})

	for _, action := range []string{"remove", "replace"} {
		t.Run(action+" while dragging", func(t *testing.T) {
			left, right := rasm.Init(&text.Text{String: "A"}), rasm.Init(&text.Text{String: "B"})
			w := rasm.Init(&Split{Left: left, Right: right, Resizable: true, InitialRatio: 0.5})
			s := coretest.New(w, 1010, 100)

			defer s.Close()

			s.Press(505, 40, 0)
			s.Motion(605, 40, 0)
			require.InDelta(t, 0.6, w.Factor(), 1e-6)

			if action == "remove" {
				w.Remove(right)
				s.Frame()
				require.Zero(t, w.Divider().Box().W)
			} else {
				require.False(t, w.ReplacePane(right, w))
				require.InDelta(t, 0.6, w.Factor(), 1e-6)
				require.True(t, w.ReplacePane(right, rasm.Init(&text.Text{String: "C"})))
			}

			require.Nil(t, s.Ctx.Grab)
			s.Release(605, 40, 0)
			require.InDelta(t, 0.5, w.Factor(), 1e-6)
		})
	}
}

func TestSplit_ReplacePane(t *testing.T) {
	t.Run("Failed same-context replacement releases incoming playback", func(t *testing.T) {
		old, next := &text.Text{}, &text.Text{}
		w := &Split{Left: &text.Text{}, Right: old}
		s := coretest.New(&column.Column{Content: []rasm.Widget{w, next}}, 410, 100)

		defer s.Close()

		anim.Setter(next.SetHeight).To(3).Repeat(-1).Play(next.AnimationPlayer()).Release()
		require.True(t, s.Ctx.Playback.Active())

		s.Ctx.SetHost(rasm.HostFuncs{RequestFunc: func() {
			if next.Detaching() && !old.Detaching() && old.Parent() == &w.Base {
				w.Remove(old)
			}
		}})
		require.False(t, w.ReplacePane(old, next))
		require.Nil(t, old.Parent())
		require.Nil(t, next.Parent())
		next.Free()
		require.False(t, s.Ctx.Playback.Active())
	})

	for _, action := range []string{"set ratio", "enable divider", "reparent"} {
		t.Run("Cleanup can "+action, func(t *testing.T) {
			left, right, next := &text.Text{}, &text.Text{}, &text.Text{}
			w := rasm.Init(&Split{Left: left, Right: right})
			root := &column.Column{Content: []rasm.Widget{w}}
			s := coretest.New(root, 410, 100)

			defer s.Close()

			old := left
			if action == "enable divider" {
				old = right
			}

			slot := w.ChildIndex(&old.Base)
			opts := anim.DefaultMotionVars()

			opts.Cleanup = func() {
				require.Same(t, w, next.ParentWidget())
				require.Same(t, next, w.Child(slot))

				switch action {
				case "set ratio":
					w.SetSplit(0.2)
				case "enable divider":
					w.SetResizable(true)
				case "reparent":
					require.True(t, root.Add(old))
				}
			}
			anim.Setter(old.SetHeight).To(3).Options(opts).Play(old.AnimationPlayer()).Release()
			require.True(t, w.ReplacePane(old, next))
			s.Frame()

			switch action {
			case "set ratio":
				require.InDelta(t, 0.2, w.Factor(), 1e-6)
				require.Equal(t, []rasm.Widget{next, right}, slices.Collect(w.Children()))
			case "enable divider":
				require.NotNil(t, w.Divider())
				require.Same(t, w.Divider(), w.Child(1))
				require.Same(t, next, w.Child(2))
			case "reparent":
				require.Same(t, root, old.ParentWidget())
				require.Equal(t, []rasm.Widget{next, right}, slices.Collect(w.Children()))
			}
		})
	}

	t.Run("Host sees exactly two attached panes during replacement", func(t *testing.T) {
		left, right, next := &text.Text{}, &text.Text{}, &text.Text{}
		w := rasm.Init(&Split{Left: left, Right: right})
		s := coretest.New(w, 410, 100)

		defer s.Close()

		changed := false

		s.Ctx.SetHost(rasm.HostFuncs{RequestFunc: func() {
			require.Equal(t, 2, w.ChildCount())
			require.Same(t, right, w.Child(1))
			require.NotEqual(t, left.Parent() == &w.Base, next.Parent() == &w.Base)

			if left.Detaching() && !changed {
				changed = true

				w.SetSplit(0.2)
			}
		}})
		require.True(t, w.ReplacePane(left, next))
		s.Frame()
		require.True(t, changed)
		require.InDelta(t, 0.2, w.Factor(), 1e-6)
	})

	for _, tc := range []struct {
		name  string
		pane  int
		frame bool
	}{
		{"left before layout", 0, false},
		{"left after layout", 0, true},
		{"right after layout", 2, true},
	} {
		t.Run("Ctrl drag cancels with borrowed "+tc.name, func(t *testing.T) {
			left, right := &text.Text{}, &text.Text{}
			w := rasm.Init(&Split{Left: left, Right: right, Resizable: true, InitialRatio: 0.5})
			s := coretest.New(w, 1010, 100)

			defer s.Close()

			s.Press(505, 40, input.Ctrl)
			s.Motion(605, 40, input.Ctrl)
			require.InDelta(t, 0.6, w.Factor(), 1e-6)
			s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &w.Base, Body: w.ChildBase(tc.pane)}, w, nil)

			if tc.frame {
				s.Frame()
			}

			next := &text.Text{}
			require.True(t, w.ReplacePane(right, next))
			s.Ctx.Popups.CloseAll()
			s.Release(605, 40, input.Ctrl)
			s.Frame()
			require.Nil(t, s.Ctx.Grab)
			require.InDelta(t, 0.5, w.Factor(), 1e-6)
			require.Equal(t, left.Box().W, next.Box().W)
		})
	}

	t.Run("Replacing a sibling preserves a borrowed pane and its share", func(t *testing.T) {
		left, right := &text.Text{String: "A"}, &text.Text{String: "B"}
		w := rasm.Init(&Split{Left: left, Right: right, Resizable: true})
		w.SetItem(left, flex.Portion(3))
		w.SetItem(right, flex.Portion(1))

		s := coretest.New(w, 410, 100)
		defer s.Close()

		s.Ctx.Popups.Open(rasm.Init(&popoverpanel.PopoverPanel{Owner: &w.Base, Body: &left.Base}), w, nil)
		s.Frame()

		next := &text.Text{String: "C"}
		require.True(t, w.ReplacePane(right, next))
		require.Same(t, s.Ctx.Popups.At(0), left.Parent())
		require.Same(t, next, w.Child(2))
		s.Ctx.Popups.CloseAll()
		s.Frame()

		require.InDelta(t, 0.75, w.Factor(), 1e-6)
		require.Equal(t, flex.Portion(3), w.Item(left))
		require.Equal(t, flex.Portion(1), w.Item(next))
		require.Equal(t, 100, next.Box().W)
	})

	t.Run("The standalone owner replaces an unbound pane in its logical slot", func(t *testing.T) {
		left, right := &text.Text{String: "A"}, &text.Text{String: "B"}
		w := &Split{Left: left, Right: right, Resizable: true}
		root := rasm.Init(&column.Column{Content: []rasm.Widget{w}})
		s := coretest.New(root, 410, 100)

		defer s.Close()

		require.False(t, root.Add(left))
		require.False(t, w.Flex.Add(&text.Text{}))
		require.False(t, w.ReplacePane(&text.Text{}, &text.Text{}))

		s.Ctx.Popups.Open(rasm.Init(&popoverpanel.PopoverPanel{Owner: &w.Base, Body: &left.Base}), w, nil)
		s.Frame()
		require.Same(t, left, w.Child(0))
		require.Equal(t, []rasm.Widget{w.Divider(), right}, slices.Collect(w.Children()))
		require.False(t, w.Add(&text.Text{}))

		next := &button.Button{}
		require.True(t, w.ReplacePane(left, next))
		require.Zero(t, s.Ctx.Popups.Len())
		require.Same(t, next, next.Text.ParentWidget())
		require.True(t, root.Add(left))
		s.Frame()
		require.Equal(t, []rasm.Widget{next, w.Divider(), right}, slices.Collect(w.Children()))
		require.Same(t, &next.Base, w.ChildBase(0))
		require.InDelta(t, 0.4, w.Factor(), 1e-6)
	})

	t.Run("Replace a focused pane", func(t *testing.T) {
		left, right := rasm.Init(&textfield.TextField{Text: "Edit"}), rasm.Init(&text.Text{String: "B"})
		w := rasm.Init(&Split{Left: left, Right: right, Resizable: true, Spacing: 10})
		w.SetSplit(0.3)

		s := coretest.New(w, 410, 100)
		defer s.Close()

		s.Click(10, 10, 0)
		require.Same(t, &left.Base, s.Focus())

		replacement := rasm.Init(&text.Text{String: "C"})
		require.True(t, w.ReplacePane(left, replacement))
		require.Nil(t, s.Focus())
		require.Nil(t, left.Parent())
		require.InDelta(t, 0.3, w.Factor(), 1e-6)
		s.Frame()
		require.Equal(t, 120, replacement.Box().W)

		require.False(t, w.ReplacePane(replacement, right))
		require.False(t, w.ReplacePane(w.Divider(), left))
		require.True(t, w.ReplacePane(right, left))
		require.Same(t, replacement, w.Child(0))
		require.Same(t, w.Divider(), w.Child(1))
		require.Same(t, left, w.Child(2))
		require.InDelta(t, 0.3, w.Factor(), 1e-6)
	})
}

func TestSplit_Placed(t *testing.T) {
	t.Run("reselecting restores an independently positioned pane", func(t *testing.T) {
		left := &text.Text{String: "A"}
		w := rasm.Init(&Split{Left: left, Right: &text.Text{String: "B"}, Resizable: true})
		rd := rasm.NewRenderer()
		layout := rasm.Layout(w, rd, rasm.Tight(400, 100))
		layout.At(rd, 10, 12)

		before := left.Box()
		rasm.Layout(left, rd, rasm.Tight(15, 20)).At(rd, 32, 30)
		layout.At(rd, 10, 12)
		require.Equal(t, before, left.Box())
	})

	t.Run("Resizable changes move the next flex child in the same frame", func(t *testing.T) {
		w := rasm.Init(&Split{Left: rasm.Init(&text.Text{String: "A"}), Right: rasm.Init(&text.Text{String: "B"})})
		next := rasm.Init(&text.Text{String: "C"})
		s := coretest.New(rasm.Init(&flex.Flex{Content: []rasm.Widget{w, next}}), 410, 100)

		defer s.Close()

		x := next.Box().X

		w.Resizable = true
		w.Relayout()
		s.Frame()
		require.NotNil(t, w.Divider())
		require.Equal(t, x+2, next.Box().X)
		require.False(t, s.Ctx.LayoutDirty)

		w.Resizable = false
		w.Relayout()
		s.Frame()
		require.Nil(t, w.Divider())
		require.Equal(t, x, next.Box().X)
		require.False(t, s.Ctx.LayoutDirty)
	})

	t.Run("Host removes the divider as the gap disappears", func(t *testing.T) {
		left, right := rasm.Init(&text.Text{String: "A"}), rasm.Init(&text.Text{String: "B"})
		w := rasm.Init(&Split{Left: left, Right: right, Resizable: true, InitialRatio: 0.5})
		s := coretest.New(w, 410, 100)

		defer s.Close()

		s.Motion(205, 40, 0)
		require.Equal(t, input.CursorEW, s.Ctx.Cursor)
		s.Ctx.SetHost(rasm.HostFuncs{CursorFunc: func(int) { w.SetResizable(false) }})
		right.SetVisible(false)
		require.NotPanics(t, func() { s.Frame() })
		require.Nil(t, w.Divider())
	})

	t.Run("Short divider stays inside the row", func(t *testing.T) {
		left, right := rasm.Init(&text.Text{String: "A"}), rasm.Init(&text.Text{String: "B"})
		w := rasm.Init(&Split{Left: left, Right: right, Resizable: true})
		s := coretest.New(
			rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{}), w, rasm.Init(&text.Text{})}}),
			400,
			200,
		)

		defer s.Close()

		frame := s.Frame()
		x := (left.Box().X + left.Box().W + right.Box().X) / 2

		for _, y := range []int{w.Box().Y - 2, w.Box().Y + w.Box().H + 2} {
			require.Equal(t, coretest.Pixel(frame, x+4, y), coretest.Pixel(frame, x, y))
		}
	})
}

func TestSplit_Resize(t *testing.T) {
	t.Run("Minimum width is live during drag", func(t *testing.T) {
		w := &editor{Resizable: true, InitialRatio: 0.5}
		w.Init()

		s := coretest.New(w, 410, 100)
		defer s.Close()

		s.Press(205, 40, 0)

		w.MinPaneUnits = 5

		s.Motion(5, 40, 0)
		require.InDelta(t, 0.25, w.Factor(), 1e-6)

		w.MinPaneUnits = 0

		s.Motion(0, 40, 0)
		s.Release(0, 40, 0)
		require.InDelta(t, 1.0/400, w.Factor(), 1e-6)
	})

	t.Run("Swipe on disabled divider scrolls parent", func(t *testing.T) {
		left, right := rasm.Init(&text.Text{String: "A"}), rasm.Init(&text.Text{String: "B"})
		w := rasm.Init(&Split{Left: left, Right: right, Resizable: true, Disabled: true})
		w.SetGeometry(rasm.Geom{Reqh: 800})

		parent := rasm.Init(&scroll.Scroll{Content: w, Height: 200})
		s := coretest.New(parent, 1010, 200)

		defer s.Close()

		x := float32(left.Box().X + left.Box().W + 2)
		s.Touch(1, input.TouchDown, x, 150, 0)
		s.Touch(1, input.TouchMove, x, 100, 0)
		s.Touch(1, input.TouchMove, x, 50, 0)
		s.Touch(1, input.TouchUp, x, 50, 0)
		require.Positive(t, parent.Scroll)
	})
	t.Run("Narrow pane follows the pointer", func(t *testing.T) {
		left, right := rasm.Init(&text.Text{String: "A"}), rasm.Init(&text.Text{String: "B"})
		w := rasm.Init(&Split{Left: left, Right: right, Resizable: true, InitialRatio: 0.2})
		s := coretest.New(w, 400, 100)

		defer s.Close()

		x := (left.Box().X + left.Box().W + right.Box().X) / 2
		start := left.Box().W

		s.Press(x, 40, 0)
		s.Motion(x-6, 40, 0)
		s.Release(x-6, 40, 0)
		s.Frame()
		require.Equal(t, start-6, left.Box().W)
	})
	t.Run("Touch scroll outside divider", func(t *testing.T) {
		left, right := rasm.Init(&text.Text{String: "A"}), rasm.Init(&text.Text{String: "B"})
		w := rasm.Init(&Split{Left: left, Right: right, Resizable: true, Events: true})
		w.SetGeometry(rasm.Geom{Reqh: 800})

		parent := rasm.Init(&scroll.Scroll{Content: w, Height: 200})
		s := coretest.New(parent, 1010, 200)

		defer s.Close()

		require.Same(t, &w.Base, rasm.Hit(parent, 100, 150))
		s.Touch(1, input.TouchDown, 100, 150, 0)
		s.Touch(1, input.TouchMove, 100, 100, 0)
		s.Touch(1, input.TouchMove, 100, 50, 0)
		s.Touch(1, input.TouchUp, 100, 50, 0)
		require.Positive(t, parent.Scroll)
	})

	t.Run("Touch", func(t *testing.T) {
		left, right := rasm.Init(&text.Text{String: "A"}), rasm.Init(&text.Text{String: "B"})
		w := rasm.Init(&Split{Left: left, Right: right, Resizable: true, InitialRatio: 0.5, Spacing: 10})
		s := coretest.New(w, 1010, 100)

		defer s.Close()

		s.Touch(1, input.TouchDown, 505, 40, 0)
		s.Touch(1, input.TouchMove, 605, 40, 0)
		s.Touch(1, input.TouchUp, 605, 40, 0)
		require.InDelta(t, 0.6, w.Factor(), 1e-6)
	})

	t.Run("Only the handle resizes, cancels and resets", func(t *testing.T) {
		left, right := rasm.Init(&text.Text{String: "A"}), rasm.Init(&text.Text{String: "B"})
		w := rasm.Init(&Split{Left: left, Right: right, Resizable: true, InitialRatio: 0.5, Spacing: 10, Events: true})
		s := coretest.New(w, 1010, 100)

		defer s.Close()

		require.Same(t, &w.grip.Base, s.Ctx.HitAt(505, 40))
		s.Press(505, 40, 0)
		s.Motion(605, 40, 0)
		require.InDelta(t, 0.6, w.Factor(), 1e-6)
		s.Ctx.CancelPress(0)
		require.InDelta(t, 0.5, w.Factor(), 1e-6)

		s.Press(100, 40, 0)
		s.Motion(200, 40, 0)
		s.Release(200, 40, 0)
		require.InDelta(t, 0.5, w.Factor(), 1e-6)

		w.SetSplit(0.6)
		s.Frame()
		s.Click(100, 40, 0)
		s.Click(100, 40, 0)
		require.InDelta(t, 0.6, w.Factor(), 1e-6)
		s.Click(605, 40, 0)
		s.Click(605, 40, 0)
		require.InDelta(t, 0.5, w.Factor(), 1e-6)
	})
}

func TestSplit_Factor(t *testing.T) {
	t.Run("A popup borrows geometry but not the pane weight", func(t *testing.T) {
		left, right := &text.Text{}, &text.Text{}
		w := rasm.Init(&Split{Left: left, Right: right, Resizable: true, InitialRatio: 0.75})
		s := coretest.New(w, 410, 100)

		defer s.Close()

		s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &w.Base, Body: &left.Base}, w, nil)
		s.Frame()
		require.InDelta(t, 0.75, w.Item(left).Grow, 1e-6)
		require.InDelta(t, 0.75, w.Factor(), 1e-6)
	})

	left, right := &text.Text{String: "left"}, &text.Text{String: "right"}
	w := rasm.Init(&Split{Left: left, Right: right})
	w.SetItem(left, flex.Portion(3))
	w.SetItem(right, flex.Portion(1))
	require.InDelta(t, 0.75, w.Factor(), 0)

	w.SetItem(left, flex.Item{})
	w.SetItem(right, flex.Item{})
	require.Zero(t, w.Factor())
}

func TestSplit_SetSplit(t *testing.T) {
	t.Run("Sole pane expands and later rules win", func(t *testing.T) {
		a, b := rasm.Init(&text.Text{String: "A"}), rasm.Init(&text.Text{String: "B"})
		w := rasm.Init(&Split{Left: a, Right: b, Resizable: true, InitialRatio: CollapseLeft, Spacing: 10})
		s := coretest.New(w, 400, 100)

		defer s.Close()

		w.Remove(b)
		s.Frame()
		require.Equal(t, 400, a.Box().W)
		w.Add(b)
		w.SetItem(a, flex.Portion(3))
		w.SetItem(b, flex.Portion(1))
		s.Frame()
		require.InDelta(t, 0.75, w.Factor(), 1e-6)
	})
	t.Run("Explicit weights replace pending ratio", func(t *testing.T) {
		a, b := rasm.Init(&text.Text{String: "A"}), rasm.Init(&text.Text{String: "B"})
		w := rasm.Init(&Split{Left: a, Right: b, Resizable: true})
		s := coretest.New(w, 400, 100)

		defer s.Close()

		w.Remove(b)
		w.SetSplit(0.3)
		w.Add(b)
		w.SetItem(a, flex.Portion(3))
		w.SetItem(b, flex.Portion(1))
		s.Frame()
		require.InDelta(t, 0.75, w.Factor(), 1e-6)
	})

	for _, side := range []string{"left", "right"} {
		t.Run("Replace "+side, func(t *testing.T) {
			a, b := rasm.Init(&text.Text{String: "A"}), rasm.Init(&text.Text{String: "B"})
			w := rasm.Init(&Split{Left: a, Right: b, Resizable: true, Spacing: 10})
			s := coretest.New(w, 400, 100)

			defer s.Close()

			if side == "left" {
				w.Remove(a)
			} else {
				w.Remove(b)
			}

			w.SetSplit(0.3)
			s.Frame()
			require.Zero(t, w.Divider().Box().W)
			require.InDelta(t, 0.3, w.Factor(), 1e-6)

			if side == "left" {
				w.AddAt(a, 0)
			} else {
				w.Add(b)
			}

			s.Frame()
			require.Equal(t, 10, w.Divider().Box().W)
			require.Equal(t, 117, a.Box().W)
			require.InDelta(t, 0.3, w.Item(a).Grow, 1e-6)
			require.InDelta(t, 0.7, w.Item(b).Grow, 1e-6)
			require.InDelta(t, 0.3, w.Factor(), 1e-6)
		})
	}

	t.Run("collapsed pane does not set height or join corners", func(t *testing.T) {
		a, b := rasm.Init(&text.Text{String: "A"}), rasm.Init(&text.Text{String: "B"})
		a.SetGeometry(rasm.Geom{Reqh: 75})
		b.SetGeometry(rasm.Geom{Reqh: 20})

		w := rasm.Init(&Split{Left: a, Right: b, Align: true})
		w.SetSplit(0)

		rd := rasm.NewRenderer()
		_, h := rasm.Layout(w, rd, rasm.Loose(0)).Preferred()
		require.InDelta(t, 20, h, 0)
		rasm.Layout(w, rd, rasm.Tight(100, 20)).At(rd, 0, 0)
		require.Equal(t, rasm.CnrAll, b.Box().Corners)
		w.SetAlign(false)
		w.SetSpacing(12)
		w.SetSplit(1)
		w.SetSplit(0.5)

		rasm.Layout(w, rd, rasm.Tight(100, 20)).At(rd, 0, 0)
		require.Equal(t, 44, a.Box().W)
	})
	t.Run("Endpoints collapse the opposite pane", func(t *testing.T) {
		left, right := rasm.Init(&text.Text{String: "left"}), rasm.Init(&text.Text{String: "right"})
		w := rasm.Init(&Split{Left: left, Right: right})
		rd := rasm.NewRenderer()

		for _, f := range []float32{0, 1, 0.5} {
			w.SetSplit(f)
			rasm.Layout(w, rd, rasm.Tight(300, 40)).At(rd, 0.25, 0)

			usable := float32(300)
			if f == 0.5 {
				usable -= rd.SpaceX()
			}

			require.InDelta(t, f*usable, left.Box().LayoutRect.W(), 0.001)
			require.InDelta(t, (1-f)*usable, right.Box().LayoutRect.W(), 0.001)
			require.InDelta(t, 0.25, left.Box().LayoutRect.Xmin, 0.001)
			require.InDelta(t, 300.25, right.Box().LayoutRect.Xmax, 0.001)
		}
	})

	left, right := rasm.Init(&text.Text{String: "left"}), rasm.Init(&text.Text{String: "right"})
	w := rasm.Init(&Split{Left: left, Right: right, InitialRatio: 0.25})
	require.InDelta(t, float32(0.25), w.Item(left).Grow, 0)
	require.InDelta(t, float32(0.75), w.Item(right).Grow, 0)
	w.SetSplit(0.5)
	require.InDelta(t, w.Item(left).Grow, w.Item(right).Grow, 0)
	require.InDelta(t, float32(0.5), w.Factor(), 0)
}
