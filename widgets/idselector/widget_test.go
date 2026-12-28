// SPDX-License-Identifier: GPL-3.0-or-later

package idselector

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/toggle"
	"github.com/stretchr/testify/require"
)

func TestIDSelector_Init(t *testing.T) {
	for _, tc := range []struct {
		name, selected, key, want string
	}{
		{"First choice from empty", "", "Home", "A"},
		{"Reselect after unlink", "B", "End", "B"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var changes []string

			w := rasm.Init(&IDSelector{
				Browse:   dropdown.Dropdown{Items: []string{"A", "B"}},
				Name:     textfield.TextField{Text: tc.selected},
				OnChange: func(name string) { changes = append(changes, name) },
			})
			s := coretest.New(w, 320, 100)

			defer s.Close()

			s.Frame()

			if tc.selected != "" {
				s.Click(w.unlink.X+2, w.unlink.Y+2, 0)
			}

			require.Empty(t, Value(w))

			pickChoice(s, w, tc.key)
			require.Zero(t, s.Ctx.Popups.Len())
			require.Equal(t, tc.want, Value(w))
			require.Equal(t, []string{tc.want}, changes)

			require.True(t, s.Ctx.History.Undo())
			require.Empty(t, Value(w))
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, tc.want, Value(w))
			require.Equal(t, []string{tc.want, "", tc.want}, changes)
		})
	}

	t.Run("Late child handlers", func(t *testing.T) {
		var calls []string

		w := rasm.Init(&IDSelector{
			Browse:   dropdown.Dropdown{Items: []string{"A", "B"}},
			Name:     textfield.TextField{Text: "A"},
			OnChange: func(name string) { calls = append(calls, name) },
		})
		s := coretest.New(w, 320, 100)

		defer s.Close()

		w.Browse.OnChange = func(string) { calls = append(calls, "browse") }
		w.Name.OnChange = func(string) { calls = append(calls, "rename") }

		h := rasm.Handlers{ChangeArgs: func(rasm.Widget, float64, float64) {
			calls = append(calls, "args")
		}}
		rasm.On(&w.Browse, h)
		rasm.On(&w.Name, h)

		s.Frame()
		pickChoice(s, w, "End")
		require.Equal(t, "B", Value(w))

		s.Motion(w.Name.X+2, w.Name.Y+2, 0)
		s.SetClipboard("Z")
		s.Key("", "v", input.Ctrl)
		require.Equal(t, []string{"browse", "args", "B", "rename", "args", "Z"}, calls)
		require.Equal(t, []string{"A", "Z"}, Items(w))
	})
}

func selectorSession(initial string) (*IDSelector, *coretest.Session) {
	w := rasm.Init(&IDSelector{
		Browse: dropdown.Dropdown{Items: []string{"A", "B"}},
		Name:   textfield.TextField{Text: initial},
	})

	return w, coretest.New(w, 320, 100)
}

func pickChoice(s *coretest.Session, w *IDSelector, key string) {
	s.Click(w.Browse.X+2, w.Browse.Y+2, 0)
	s.Key("", key, 0)
	s.Key("", "Return", 0)
}

func pasteName(s *coretest.Session, w *IDSelector, name string) {
	s.Motion(w.Name.X+2, w.Name.Y+2, 0)
	s.SetClipboard(name)
	s.Key("", "v", input.Ctrl)
}

func TestIDSelector_RestoreChildUndo(t *testing.T) {
	for _, tc := range []struct {
		name, first, second     string
		firstItems, secondItems []string
		live                    bool
	}{
		{"Pick then rename", "B", "Z", []string{"A", "B"}, []string{"A", "Z"}, false},
		{"Rename then pick", "Z", "B", []string{"Z", "B"}, []string{"Z", "B"}, false},
		{"Live pick then rename", "B", "Bx", []string{"A", "B"}, []string{"A", "Bx"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, s := selectorSession("A")

			defer s.Close()

			s.Frame()

			if tc.live {
				w.Name.Live = true

				s.Click(w.Name.X+2, w.Name.Y+2, 0)
				s.Key("", "a", input.Ctrl)
				s.Key("B", "B", 0)
				s.Key("x", "x", 0)
				s.Key("", "Return", 0)
			} else {
				pasteName(s, w, tc.first)
				pasteName(s, w, tc.second)
			}

			require.Equal(t, tc.second, Value(w))
			require.Equal(t, tc.secondItems, Items(w))

			var calls []string

			w.Name.OnChange = func(string) { calls = append(calls, "name") }
			w.OnChange = func(name string) { calls = append(calls, name) }

			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, tc.first, Value(w))
			require.Equal(t, tc.firstItems, Items(w))
			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, "A", Value(w))
			require.Equal(t, []string{"A", "B"}, Items(w))

			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, tc.first, Value(w))
			require.Equal(t, tc.firstItems, Items(w))
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, tc.second, Value(w))
			require.Equal(t, tc.secondItems, Items(w))
			require.Equal(t, []string{"name", tc.first, "name", "A", "name", tc.first, "name", tc.second}, calls)
		})
	}

	t.Run("Borrowed dropdown keeps selector history", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		s.Frame()
		pickChoice(s, w, "End")
		require.Equal(t, "B", Value(w))
		s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &w.Base, Body: &w.Browse.Base}, w, nil)
		require.True(t, w.Browse.Borrowed())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "A", Value(w))

		SetIDSelectorItems(w, []string{"B", "A"})
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", Value(w))
		require.True(t, s.Ctx.History.Undo())
		s.Ctx.Popups.CloseAll()
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", Value(w))
	})

	for _, tc := range []struct {
		name, initial, first, second, before, after string
	}{
		{"Successive picks", "", "Home", "End", "A", "B"},
		{"Reset after pick", "A", "End", "BackSpace", "B", "A"},
		{"Reselect after unlink", "A", "End", "Unlink", "", "B"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, s := selectorSession(tc.initial)

			defer s.Close()

			s.Frame()
			pickChoice(s, w, tc.first)

			switch tc.second {
			case "BackSpace":
				s.Motion(w.Browse.X+2, w.Browse.Y+2, 0)
				s.Key("", "BackSpace", 0)
			case "Unlink":
				s.Click(w.unlink.X+2, w.unlink.Y+2, 0)
				require.Empty(t, Value(w))
				pickChoice(s, w, "End")
			default:
				pickChoice(s, w, tc.second)
			}

			require.Equal(t, tc.after, Value(w))
			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, tc.before, Value(w))
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, tc.after, Value(w))
		})
	}

	t.Run("Replay dispatches child before selector", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		s.Frame()
		pickChoice(s, w, "End")
		SetIDSelectorItems(w, []string{"B", "A"})

		var calls []string

		w.Browse.OnChange = func(name string) { calls = append(calls, "browse:"+name) }
		w.OnChange = func(name string) { calls = append(calls, "selector:"+name) }
		rasm.On(&w.Browse, rasm.Handlers{ChangeArgs: func(_ rasm.Widget, index, _ float64) {
			calls = append(calls, "args:"+w.Browse.ItemText(int(index)))
		}})
		require.True(t, s.Ctx.History.Undo())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"browse:A", "args:A", "selector:A", "browse:B", "args:B", "selector:B"}, calls)
	})

	t.Run("Replay unlisted names still runs the dropdown hook", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		s.Frame()
		pickChoice(s, w, "End")
		SetIDSelectorItems(w, []string{"X"})

		var calls []string

		w.Browse.BeforeChange = func() {
			calls = append(calls, "before")

			SetIDSelectorItems(w, Items(w))
		}
		w.Browse.OnChange = func(string) { calls = append(calls, "browse") }
		w.OnChange = func(name string) { calls = append(calls, name) }

		require.True(t, s.Ctx.History.Undo())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"before", "browse", "A", "before", "browse", "B"}, calls)
	})
}

func TestIDSelector_ChildUndo(t *testing.T) {
	t.Run("Ctrl wheel on borrowed dropdown", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		s.Frame()
		s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &w.Base, Body: &w.Browse.Base}, w, nil)
		s.Frame()
		s.Wheel(w.Browse.X+2, w.Browse.Y+2, -1, input.Ctrl)
		require.True(t, w.Browse.Borrowed())
		require.Equal(t, "B", Value(w))
		s.Ctx.Popups.CloseAll()

		SetIDSelectorItems(w, []string{"B", "A"})
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "A", Value(w))
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", Value(w))
	})

	t.Run("Commit borrowed name", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		s.Frame()
		s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &w.Base, Body: &w.Name.Base}, w, nil)
		s.Frame()
		s.Click(w.Name.X+2, w.Name.Y+2, 0)
		s.Key("", "a", input.Ctrl)
		s.Key("Z", "Z", 0)
		s.Key("", "Return", 0)
		require.True(t, w.Name.Borrowed())
		require.Equal(t, []string{"Z", "B"}, Items(w))

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"A", "B"}, Items(w))
		s.Ctx.Popups.CloseAll()
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"Z", "B"}, Items(w))
	})

	t.Run("Disable undo after init", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		w.Browse.NoUndo = true

		s.Frame()
		pickChoice(s, w, "End")
		require.Equal(t, "B", Value(w))
		require.False(t, s.Ctx.History.Undo())
	})

	t.Run("Enable undo after init", func(t *testing.T) {
		w := rasm.Init(&IDSelector{
			Browse: dropdown.Dropdown{Items: []string{"A", "B"}, NoUndo: true},
			Name:   textfield.TextField{Text: "A"},
		})
		s := coretest.New(w, 320, 100)

		defer s.Close()

		w.Browse.NoUndo = false

		s.Frame()
		pickChoice(s, w, "End")
		require.Equal(t, "B", Value(w))
		SetIDSelectorItems(w, []string{"B", "A"})
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "A", Value(w))
		require.False(t, s.Ctx.History.Undo())
	})

	t.Run("Detaching during replay drops the child history", func(t *testing.T) {
		w := &IDSelector{Browse: dropdown.Dropdown{Items: []string{"A", "B"}}}
		root := rasm.Init(&column.Column{Content: []rasm.Widget{w}})
		s := coretest.New(root, 320, 100)

		defer s.Close()

		s.Frame()
		pickChoice(s, w, "Home")
		pickChoice(s, w, "End")
		require.Equal(t, "B", Value(w))

		w.Browse.OnChange = func(string) { root.Remove(w) }

		require.True(t, s.Ctx.History.Undo())
		require.Nil(t, w.Ctx())
		require.False(t, s.Ctx.History.Undo())
		require.False(t, s.Ctx.History.Redo())
	})
}

func TestIDSelector_SetEnabled(t *testing.T) {
	t.Run("Disabled name rejects paste", func(t *testing.T) {
		w := rasm.Init(&IDSelector{
			Disabled: true,
			Browse:   dropdown.Dropdown{Items: []string{"A"}, Disabled: true},
			Name:     textfield.TextField{Text: "A"},
		})
		s := coretest.New(w, 320, 40)

		defer s.Close()

		s.Frame()
		s.SetClipboard("Z")
		s.Motion(w.Name.X+2, w.Name.Y+2, 0)
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "A", Value(w))
		require.False(t, s.Ctx.History.Undo())

		w.SetEnabled(true)
		require.False(t, w.Browse.Enabled())
		s.Key("", "v", input.Ctrl)
		require.Equal(t, []string{"Z"}, Items(w))
	})
}

func TestSetIDSelectorValue(t *testing.T) {
	var calls []string

	root := rasm.Init(&column.Column{})
	n := rasm.Init(&IDSelector{
		Browse:   dropdown.Dropdown{Items: []string{"A", "B"}},
		OnChange: func(name string) { calls = append(calls, name) },
	})
	SetIDSelectorValue(n, "A")
	root.Add(n)

	s := coretest.New(root, 320, 80)

	defer s.Close()

	s.Ctx.Tap = func(e rasm.Event) {
		if c, ok := e.(rasm.ChangeEvent); ok && c.N == &n.Base {
			calls = append(calls, "tap")
		}
	}

	SetIDSelectorValue(n, "B")
	SetIDSelectorValue(n, "B")
	SetIDSelectorValueSilent(n, "A")
	require.Equal(t, []string{"A", "tap", "B"}, calls)

	calls = nil

	n.OnNew = func(string) { calls = append(calls, "new") }
	n.Browse.OnChange = func(string) { calls = append(calls, "browse") }
	n.Name.OnChange = func(string) { calls = append(calls, "rename") }
	n.Browse.SetValue(1)
	n.Name.SetValueString("C")
	Duplicate(n)
	require.Equal(t, []string{"browse", "tap", "B", "rename", "tap", "C", "tap", "C.001", "new"}, calls)

	rasm.On(n, rasm.Handlers{Change: func(w rasm.Widget) { root.Remove(w) }})
	SetIDSelectorValue(n, "A")
	require.Nil(t, n.Ctx())
	require.Equal(t, "tap", calls[len(calls)-1])
}

func TestSetIDSelectorValueSilent(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  func(*IDSelector, string)
	}{
		{"silent", SetIDSelectorValueSilent},
		{"notifying", SetIDSelectorValue},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var changes []string

			n := rasm.Init(&IDSelector{
				Browse:   dropdown.Dropdown{Items: []string{"A"}},
				Name:     textfield.TextField{Text: "A"},
				OnChange: func(name string) { changes = append(changes, name) },
			})
			s := coretest.New(n, 320, 40)

			defer s.Close()

			s.Click(n.Name.X+n.Name.W/2, n.Name.Y+n.Name.H/2, 0)
			s.Key("x", "x", 0)
			require.Contains(t, n.Name.Edit.Text, "x")
			require.Equal(t, "A", Value(n))

			tc.set(n, "A")
			s.Key("", "Return", 0)
			require.Equal(t, "A", Value(n))
			require.Equal(t, []string{"A"}, Items(n))
			require.Empty(t, changes)
			require.False(t, s.Ctx.History.Undo())
		})
	}
}

func TestIdSelectorRenamed(t *testing.T) {
	t.Run("Explicit change with redraw before delivery", func(t *testing.T) {
		w, s := selectorSession("B")

		defer s.Close()

		s.Frame()

		w.Name.BeforeChange = s.Ctx.Redraw
		w.Name.Text = "Z"
		rasm.Changed(&w.Name)
		require.Equal(t, []string{"A", "Z"}, Items(w))
	})

	t.Run("Direct edit during selector notification", func(t *testing.T) {
		w, s := selectorSession("B")

		defer s.Close()

		s.Frame()

		w.OnChange = func(string) {
			w.Name.Text = "A"
			w.Redraw()
		}
		pasteName(s, w, "Z")
		require.Equal(t, "A", w.Browse.ItemText(int(w.Browse.Value)))
	})

	for _, tc := range []struct {
		name                   string
		beforeUndo, beforeRedo []string
	}{
		{"Remove source before undo", []string{"B"}, []string{"B"}},
		{"Remove destination before redo", []string{"A", "B"}, []string{"X", "A"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, s := selectorSession("A")

			defer s.Close()

			s.Frame()
			pasteName(s, w, "B")
			require.Equal(t, "B", Value(w))
			require.Equal(t, []string{"A", "B"}, Items(w))

			SetIDSelectorItems(w, tc.beforeUndo)
			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, "A", Value(w))
			require.Equal(t, tc.beforeUndo, Items(w))

			SetIDSelectorItems(w, tc.beforeRedo)
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, "B", Value(w))
			require.Equal(t, tc.beforeRedo, Items(w))
		})
	}

	t.Run("Rename undo encounters a different item with the old name", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		s.Frame()
		pasteName(s, w, "Z")
		require.Equal(t, []string{"Z", "B"}, Items(w))

		SetIDSelectorItems(w, []string{"Z", "B", "A"})
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "A", Value(w))
		require.Equal(t, []string{"Z", "B", "A"}, Items(w))

		SetIDSelectorItems(w, []string{"B", "A"})
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "Z", Value(w))
		require.Equal(t, []string{"B", "A"}, Items(w))
	})

	t.Run("Redo after selecting an unrelated item", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		s.Frame()
		pasteName(s, w, "B")
		require.True(t, s.Ctx.History.Undo())
		SetIDSelectorItems(w, []string{"A", "X"})
		SetIDSelectorValue(w, "X")
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", Value(w))
		require.Equal(t, []string{"A", "X"}, Items(w))
	})

	for _, handler := range []string{"BeforeChange", "OnChange"} {
		t.Run("Remove existing destination during "+handler, func(t *testing.T) {
			w, s := selectorSession("A")

			defer s.Close()

			if handler == "BeforeChange" {
				w.Name.BeforeChange = func() { SetIDSelectorItems(w, []string{"X", "A"}) }
			} else {
				w.Name.OnChange = func(string) { SetIDSelectorItems(w, []string{"X", "A"}) }
			}

			s.Frame()
			pasteName(s, w, "B")
			require.Equal(t, "B", Value(w))
			require.Equal(t, []string{"X", "A"}, Items(w))
		})
	}

	t.Run("Callback refresh during undo", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		s.Frame()
		pasteName(s, w, "B")

		w.Name.OnChange = func(string) { SetIDSelectorItems(w, []string{"B", "X"}) }

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "A", Value(w))
		require.Equal(t, []string{"B", "X"}, Items(w))
	})

	t.Run("Undo paste of existing name after removal", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		s.Frame()
		pickChoice(s, w, "End")
		SetIDSelectorItems(w, []string{"X"})

		s.Motion(w.Name.X+2, w.Name.Y+2, 0)
		s.SetClipboard("X")
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "X", Value(w))

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "B", Value(w))
		require.Equal(t, []string{"X"}, Items(w))
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "X", Value(w))
		require.Equal(t, []string{"X"}, Items(w))
	})

	for _, tc := range []struct {
		name, initial string
		reorder, want []string
	}{
		{"Name overrides initial choice", "A", nil, []string{"A", "Z"}},
		{"Reordered choices", "", []string{"B", "A"}, []string{"Z", "A"}},
		{"Removed choice", "", []string{"X"}, []string{"X"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := rasm.Init(&IDSelector{
				Browse: dropdown.Dropdown{Items: []string{"A", "B"}, Initial: tc.initial},
				Name:   textfield.TextField{Text: "B"},
			})
			s := coretest.New(w, 320, 100)

			defer s.Close()

			if tc.reorder != nil {
				SetIDSelectorItems(w, tc.reorder)
			}

			s.Frame()
			s.Click(w.Name.X+2, w.Name.Y+2, 0)
			s.Key("", "a", input.Ctrl)
			s.Key("Z", "Z", 0)
			s.Key("", "Return", 0)
			require.Equal(t, "Z", Value(w))
			require.Equal(t, tc.want, Items(w))
		})
	}

	for _, handler := range []string{"BeforeChange", "OnChange"} {
		t.Run("Rename reorders choices during "+handler, func(t *testing.T) {
			w, s := selectorSession("B")

			defer s.Close()

			refresh := func() {
				s.Ctx.Redraw()
				SetIDSelectorItems(w, []string{"B", "A"})
			}
			if handler == "BeforeChange" {
				w.Name.BeforeChange = refresh
			} else {
				w.Name.OnChange = func(string) { refresh() }
			}

			s.Frame()
			pasteName(s, w, "Z")
			require.Equal(t, []string{"Z", "A"}, Items(w))

			w.Name.BeforeChange = w.Redraw
			w.Name.OnChange = func(string) { w.Redraw() }

			SetIDSelectorItems(w, []string{"X", "Z", "A"})
			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, []string{"X", "B", "A"}, Items(w))
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, []string{"X", "Z", "A"}, Items(w))
		})
	}

	var changes []string

	n := rasm.Init(&IDSelector{
		Browse:   dropdown.Dropdown{Items: []string{"A"}},
		Name:     textfield.TextField{Text: "A"},
		OnChange: func(name string) { changes = append(changes, name) },
	})
	s := coretest.New(n, 320, 40)

	defer s.Close()

	taps := 0

	s.Ctx.Tap = func(e rasm.Event) {
		if c, ok := e.(rasm.ChangeEvent); ok && c.N == &n.Base {
			taps++
		}
	}
	s.Click(n.Name.X+n.Name.W/2, n.Name.Y+n.Name.H/2, 0)
	s.Key("x", "x", 0)
	s.Key("", "Return", 0)
	require.Equal(t, []string{Value(n)}, changes)
	require.Contains(t, Value(n), "x")

	require.True(t, s.Ctx.History.Undo())
	require.Equal(t, []string{"A"}, Items(n))
	require.Equal(t, []string{"A"}, changes[1:])
	require.Equal(t, 2, taps)
}

func TestValue(t *testing.T) {
	var (
		changed string
		created string
	)

	unlinked := 0
	sel := rasm.Init(&IDSelector{
		Browse: dropdown.Dropdown{
			Items:     []string{"Metal", "Glass"},
			ItemIcons: []icons.Icon{icons.Material(), icons.Material()},
		},
		Name:     textfield.TextField{Text: "Metal"},
		FakeUser: toggle.Toggle{Value: 1},
		OnChange: func(name string) { changed = name },
		OnNew:    func(name string) { created = name },
		OnUnlink: func() { unlinked++ },
	})
	checkSelectorControls(t, sel)

	browse, name := &sel.Browse, &sel.Name
	dup, unlink := sel.Child(3), sel.Child(4)

	root := rasm.Init(&column.Column{Content: []rasm.Widget{sel}})
	ctx := coretest.Bind(root)

	defer ctx.Free()

	// picking from the menu selects the name
	browse.SetValue(1)
	require.Equal(t, "Glass", changed)
	require.Equal(t, "Glass", name.Text)
	require.Equal(t, "Glass", Value(sel))

	// renaming the selected item renames it in place
	name.SetValueString("Plastic")
	require.Equal(t, "Plastic", changed)
	require.Equal(t, []string{"Metal", "Plastic"}, Items(sel))
	require.Equal(t, 1, int(browse.Value))
	require.Equal(t, []icons.Icon{icons.Material(), icons.Material()}, browse.ItemIcons)

	// a duplicate gets the next free .NNN name and reports OnNew
	rasm.Click(dup)
	require.Equal(t, []string{"Metal", "Plastic", "Plastic.001"}, Items(sel))
	require.Equal(t, "Plastic.001", Value(sel))
	require.Equal(t, "Plastic.001", created)
	require.Equal(t, "Plastic.001", changed)
	rasm.Click(dup)
	require.Equal(t, "Plastic.001.001", Value(sel))

	// unlink clears the name but keeps the items
	rasm.Click(unlink)
	require.Empty(t, Value(sel))
	require.Equal(t, 1, unlinked)
	require.Len(t, Items(sel), 4)

	t.Run("Empty selection uses Data as the base name", func(t *testing.T) {
		rasm.Click(dup)
		require.Equal(t, "Data.001", Value(sel))
		require.Contains(t, Items(sel), "Data.001")
		require.Equal(t, "Data.001", created)
		SetIDSelectorValueSilent(sel, "")
		rasm.Click(dup)
		require.Equal(t, "Data.002", Value(sel))
		require.Equal(t, "Data.002", created)
	})
}

func checkSelectorControls(t *testing.T, sel *IDSelector) {
	t.Helper()
	require.Equal(t, "idselector", sel.Type())

	browse, fake, name := &sel.Browse, &sel.FakeUser, &sel.Name
	require.Equal(t, "dropdown", browse.Type())
	require.True(t, browse.IconOnly)

	require.Equal(t, []string{"Metal", "Glass"}, Items(sel))
	require.Equal(t, []icons.Icon{icons.Material(), icons.Material()}, browse.ItemIcons, "one icon per item")
	require.Equal(t, "textfield", name.Type())
	require.Equal(t, "Metal", Value(sel))

	empty := rasm.Init(&IDSelector{Browse: dropdown.Dropdown{Items: []string{"Metal", "Glass"}}})

	require.Empty(t, Value(empty))
	require.Equal(t, "toggle", fake.Type())
	require.True(t, fake.Embossed())
	require.Equal(t, icons.FakeUserOff(), fake.Icon)
	require.Equal(t, icons.FakeUserOn(), fake.IconOn)
	require.True(t, FakeUser(sel))
}

func TestIDSelector_Child(t *testing.T) {
	sel := rasm.Init(&IDSelector{})
	sel.Init()
	require.Equal(t, 5, sel.ChildCount())
	require.Nil(t, sel.Child(-1))
	require.Nil(t, sel.Child(5))

	for i, child := range []rasm.Widget{&sel.Browse, &sel.Name, &sel.FakeUser, &sel.duplicate, &sel.unlink} {
		require.Same(t, child, sel.Child(i))
		require.Same(t, sel, child.BaseWidget().ParentWidget())
	}
}

func TestIDSelector_Arrange(t *testing.T) {
	sel := rasm.Init(&IDSelector{
		Browse: dropdown.Dropdown{Items: []string{"Metal"}},
		Name:   textfield.TextField{Text: "Metal"},
	})
	rd := rasm.NewRenderer()
	rasm.Arrange(sel, 0, 0, 300, 20, rd)

	name := &sel.Name
	width := name.W

	rasm.Arrange(sel, 0, 0, 400, 20, rd)
	require.Equal(t, width+100, name.W)
	require.Zero(t, name.Corners)
	require.Equal(t, 400, sel.unlink.X+sel.unlink.W)

	for i := 1; i < sel.ChildCount(); i++ {
		child := sel.Child(i).BaseWidget()
		prev := sel.Child(i - 1).BaseWidget()
		require.Equal(t, prev.X+prev.W, child.X)
	}
}

func TestSetIDSelectorItems(t *testing.T) {
	t.Run("Rename after adding the edited name", func(t *testing.T) {
		w, s := selectorSession("B")

		defer s.Close()

		s.Frame()

		w.Name.Text = "Z"
		w.Redraw()
		SetIDSelectorItems(w, []string{"B", "Z"})
		require.Equal(t, "Z", w.Browse.ItemText(int(w.Browse.Value)))

		pasteName(s, w, "Y")
		require.Equal(t, []string{"B", "Y"}, Items(w))
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"B", "Z"}, Items(w))
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"B", "Y"}, Items(w))
	})

	for _, action := range []string{"Pick", "Edit"} {
		t.Run(action+" initial name after direct edit", func(t *testing.T) {
			w, s := selectorSession("B")

			defer s.Close()

			s.Frame()

			w.Name.Text = "A"
			w.Redraw()
			SetIDSelectorItems(w, []string{"B", "A"})
			require.Equal(t, "A", w.Browse.ItemText(int(w.Browse.Value)))

			refresh := func() { SetIDSelectorItems(w, []string{"B", "C"}) }
			if action == "Pick" {
				w.Browse.BeforeChange = refresh
				pickChoice(s, w, "Home")
				require.Equal(t, "B", Value(w))
				require.True(t, s.Ctx.History.Undo())
				require.Equal(t, "A", Value(w))
				require.True(t, s.Ctx.History.Redo())
			} else {
				w.Name.Text = "B"
				w.Redraw()
				s.Frame()
				refresh()
				require.False(t, s.Ctx.History.Undo())
			}

			require.Equal(t, "B", w.Browse.ItemText(int(w.Browse.Value)))
		})
	}

	for _, tc := range []struct {
		name  string
		items []string
		undo  bool
	}{
		{"Remove previous", []string{"A", "C"}, false},
		{"Remove pick", []string{"B", "C"}, false},
		{"Remove both", []string{"X"}, false},
		{"Remove previous on undo", []string{"B", "C"}, true},
	} {
		t.Run("BeforeChange "+tc.name, func(t *testing.T) {
			w, s := selectorSession("B")

			defer s.Close()

			refresh := func() { SetIDSelectorItems(w, tc.items) }
			if !tc.undo {
				w.Browse.BeforeChange = refresh
			}

			s.Frame()
			pickChoice(s, w, "Home")
			require.Equal(t, "A", Value(w))

			w.Browse.BeforeChange = refresh

			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, "B", Value(w))
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, "A", Value(w))
			require.Equal(t, tc.items, Items(w))
		})
	}

	t.Run("Pick after removal", func(t *testing.T) {
		w, s := selectorSession("B")

		defer s.Close()

		SetIDSelectorItems(w, []string{"X"})
		s.Frame()
		pickChoice(s, w, "Home")
		require.Equal(t, "X", Value(w))
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "B", Value(w))
		require.Equal(t, []string{"X"}, Items(w))
	})

	for _, handler := range []string{"BeforeChange", "OnChange", "ChangeArgs"} {
		t.Run("Refresh during "+handler, func(t *testing.T) {
			var calls []string

			w, s := selectorSession("B")

			defer s.Close()

			w.OnChange = func(name string) { calls = append(calls, "selector:"+name) }
			w.Browse.BeforeChange = func() {
				calls = append(calls, "before")

				if handler == "BeforeChange" {
					SetIDSelectorItems(w, []string{"B", "A"})
				}
			}
			w.Browse.OnChange = func(name string) {
				calls = append(calls, "browse:"+name)

				if handler == "OnChange" {
					SetIDSelectorItems(w, Items(w))
				}
			}
			rasm.On(&w.Browse, rasm.Handlers{ChangeArgs: func(rasm.Widget, float64, float64) {
				calls = append(calls, "args")

				if handler == "ChangeArgs" {
					SetIDSelectorItems(w, []string{"B", "A"})
				}
			}})
			s.Frame()
			pickChoice(s, w, "Home")
			require.Equal(t, []string{"before", "browse:A", "args", "selector:A"}, calls)
			require.Equal(t, "A", Value(w))
			require.Equal(t, "A", w.Browse.ItemText(int(w.Browse.Value)))

			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, "B", Value(w))
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, "A", Value(w))
		})
	}

	for _, tc := range []struct {
		name, initial, key, pick string
		items                    []string
	}{
		{"Append after empty selection", "", "Home", "A", []string{"A", "B", "C"}},
		{"Reorder after picking B", "A", "End", "B", []string{"B", "A"}},
		{"Remove the initial choice", "B", "Home", "A", []string{"A", "C"}},
		{"Remove both choices", "B", "Home", "A", []string{"X"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, s := selectorSession(tc.initial)

			defer s.Close()

			s.Frame()
			pickChoice(s, w, tc.key)
			require.Equal(t, tc.pick, Value(w))
			SetIDSelectorItems(w, tc.items)

			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, tc.initial, Value(w))
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, tc.pick, Value(w))
			require.Equal(t, tc.items, Items(w))

			s.Motion(w.Browse.X+2, w.Browse.Y+2, 0)
			s.Key("", "BackSpace", 0)
			require.Equal(t, tc.initial, Value(w))
			require.Equal(t, tc.items, Items(w))
		})
	}

	sel := rasm.Init(&IDSelector{
		Browse: dropdown.Dropdown{Items: []string{"Metal", "Glass"}},
		Name:   textfield.TextField{Text: "Glass"},
	})
	s := coretest.New(sel, 320, 100)

	defer s.Close()

	s.Click(sel.Browse.W/2, sel.Browse.H/2, 0)
	require.Equal(t, 1, s.Ctx.Popups.Len())

	names := []string{"Wood"}
	SetIDSelectorItems(sel, names)
	require.Zero(t, s.Ctx.Popups.Len())
	require.Empty(t, sel.Browse.ItemText(int(sel.Browse.Value)))
	require.Equal(t, "Glass", Value(sel))

	names[0] = "Changed"

	Items(sel)[0] = "Edited"

	require.Equal(t, []string{"Wood"}, sel.Browse.Items)
}

func TestDuplicate(t *testing.T) {
	t.Run("Reset to empty after adding an item", func(t *testing.T) {
		w, s := selectorSession("")

		defer s.Close()

		s.Frame()
		s.Click(w.duplicate.X+2, w.duplicate.Y+2, 0)
		require.Equal(t, "Data.001", Value(w))
		s.Motion(w.Browse.X+2, w.Browse.Y+2, 0)
		s.Key("", "BackSpace", 0)
		require.Empty(t, Value(w))
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "Data.001", Value(w))
	})
}

func TestItems(t *testing.T) {
	var changed string

	sel := rasm.Init(&IDSelector{
		Browse:   dropdown.Dropdown{Items: []string{"Metal", "Plastic"}},
		Name:     textfield.TextField{Text: "Plastic"},
		FakeUser: toggle.Toggle{Value: 1},
	})
	ctx := coretest.Bind(sel)

	defer ctx.Free()

	sel.OnChange = func(name string) { changed = name }

	browse := &sel.Browse
	browse.SetIcons([]icons.Icon{icons.Material(), icons.Material()})
	require.Equal(t, 1, int(browse.Value))

	// the value setter selects an item and reports, silent does not
	SetIDSelectorValue(sel, "Metal")
	require.Equal(t, "Metal", changed)
	require.Equal(t, 0, int(browse.Value))

	changed = ""

	SetIDSelectorValueSilent(sel, "Plastic")
	require.Empty(t, changed)
	require.Equal(t, 1, int(browse.Value))
	SetIDSelectorValueSilent(sel, "Metal")
	browse.Reset()
	require.Equal(t, "Plastic", Value(sel))
	require.Equal(t, "Plastic", changed)

	// external item replacement keeps an icon per item
	SetIDSelectorItems(sel, []string{"Wood", "Stone", "Air"})
	require.Equal(t, []string{"Wood", "Stone", "Air"}, Items(sel))
	require.Equal(t, []icons.Icon{icons.Material(), icons.Material(), icons.Material()}, browse.ItemIcons)

	SetIDSelectorFakeUser(sel, false)
	require.False(t, FakeUser(sel))
	sel.FakeUser.Reset()
	require.True(t, FakeUser(sel))
}
