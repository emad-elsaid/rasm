// SPDX-License-Identifier: GPL-3.0-or-later

package menu_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/popover"
	"github.com/emad-elsaid/rasm/widgets/search"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/stretchr/testify/require"
)

type contextProvider struct{ rasm.Base }

func (*contextProvider) ContextItems() []rasm.MenuItem {
	items := make([]rasm.MenuItem, 17)
	for i := range items {
		items[i] = rasm.MenuItem{Text: "Action", Enabled: 1}
	}

	items[16].Text = "Last"

	return items
}

func TestBind(t *testing.T) {
	t.Run("paste takes one clipboard snapshot including leading line breaks", func(t *testing.T) {
		area := textarea.New("replace", textarea.Opt{Rows: 3})
		s := coretest.New(column.New(column.Opt{}, area), 480, 360)

		defer s.Close()

		menu.Bind(s.Ctx)

		reads := 0

		s.Ctx.SetHost(rasm.HostFuncs{ClipGetFunc: func() (string, bool) {
			reads++
			if reads == 1 {
				return "\nαβ", true
			}

			return "", true
		}})
		s.Frame()
		s.Ctx.FocusNode(area)
		s.Key("", "a", rasm.Ctrl)
		s.Ctx.ContextMenu(10, 10, 0)
		s.Frame()
		clickAction(t, s, "Paste")

		require.Equal(t, 1, reads)
		require.Equal(t, "\nαβ", area.TextValue())
	})

	t.Run("editing in a popover keeps the panel open", func(t *testing.T) {
		field := text.New("", "draft", text.Opt{})
		panel := popover.New("Edit", popover.Opt{}, field)
		s := coretest.New(column.New(column.Opt{}, panel), 480, 360)

		defer s.Close()

		menu.Bind(s.Ctx)
		s.Frame()
		s.Click(10, 10, 0)
		s.Frame()
		require.Equal(t, 1, s.Ctx.PopupCount())

		x, y := field.X+5, field.Y+field.H/2
		s.Click(x, y, 0)
		s.Key("", "a", rasm.Ctrl)

		edit := field.Edit

		require.NotNil(t, edit)
		s.Ctx.ContextMenu(x, y, 0)
		s.Frame()
		require.Equal(t, 2, s.Ctx.PopupCount())

		m := rasm.As[*menu.Menu](s.Ctx.Popup(1))
		r := m.RowRect(4)
		require.Equal(t, "Copy", m.RowText(4))
		s.Ctx.ContextMenu(r.Xmin+5, r.Ymin+5, 0)
		require.Same(t, edit, field.Edit)

		s.Click(r.Xmin+5, r.Ymin+5, 0)
		s.Frame()
		require.Equal(t, "draft", s.Clipboard())
		require.Equal(t, 1, s.Ctx.PopupCount())
		require.Same(t, edit, field.Edit)
	})

	t.Run("shortcuts and menu navigation share the search edit", func(t *testing.T) {
		field := search.New("café", search.Opt{})
		s := coretest.New(column.New(column.Opt{}, field), 480, 360)

		defer s.Close()

		menu.Bind(s.Ctx)
		s.Frame()
		s.Ctx.ContextMenu(80, 10, 0)
		s.Frame()
		s.Key("", "End", 0)
		s.Key("", "Return", 0)
		require.Zero(t, s.Ctx.PopupCount())
		s.Key("", "x", rasm.Ctrl)

		require.Equal(t, "café", s.Clipboard())
		require.Empty(t, field.Edit.Text)
		s.Key("", "v", rasm.Ctrl)
		s.Key("", "a", rasm.Ctrl)
		s.Ctx.ContextMenu(80, 10, 0)
		s.SetClipboard("other")
		s.Key("", "c", rasm.Ctrl)
		require.Zero(t, s.Ctx.PopupCount())
		require.Equal(t, "café", s.Clipboard())

		s.Frame()
	})

	t.Run("right click preserves the selection and edit history", func(t *testing.T) {
		field := text.New("", "one two", text.Opt{Live: true})
		s := coretest.New(column.New(column.Opt{}, field), 480, 360)

		defer s.Close()

		menu.Bind(s.Ctx)
		s.Frame()

		x, y := field.X+s.Ctx.RD.Pad(), field.Y+field.H/2
		s.Press(x, y, 0)
		s.Motion(x+rasm.IRound(s.Ctx.RD.TextWidth("one", false)), y, rasm.Button1)
		s.Release(x+rasm.IRound(s.Ctx.RD.TextWidth("one", false)), y, 0)
		require.NotNil(t, field.Edit)

		edit := field.Edit
		require.Equal(t, 3, edit.Caret)

		for _, step := range []struct{ action, want string }{
			{"Copy", "one two"},
			{"Cut", " two"},
			{"Paste", "one two"},
			{"Undo", " two"},
			{"Redo", "one two"},
			{"Select All", "one two"},
			{"Delete", ""},
		} {
			s.Ctx.ContextMenu(x+3, y, 0)
			s.Frame()
			require.Same(t, edit, field.Edit)
			clickAction(t, s, step.action)
			require.Same(t, edit, field.Edit)
			require.Equal(t, step.want, field.Text, step.action)
			require.Equal(t, "one", s.Clipboard())
		}
	})

	t.Run("multiline menu dismisses without clearing focus", func(t *testing.T) {
		area := textarea.New("one\ntwo", textarea.Opt{Rows: 4})
		s := coretest.New(column.New(column.Opt{}, area), 480, 360)

		defer s.Close()

		menu.Bind(s.Ctx)
		s.Frame()
		s.Ctx.ContextMenu(10, 10, 0)
		s.Frame()
		clickAction(t, s, "Select All")
		s.Ctx.ContextMenu(10, 10, 0)
		s.Key("", "Escape", 0)
		require.Zero(t, s.Ctx.PopupCount())
		require.Same(t, &area.Base, s.Ctx.Focus)

		s.Key("", "c", rasm.Ctrl)
		require.Equal(t, "one\ntwo", s.Clipboard())
		s.Ctx.ContextMenu(10, 10, 0)
		s.Frame()
		clickAction(t, s, "Cut")
		require.Empty(t, area.TextValue())
		s.Key("", "z", rasm.Ctrl)
		require.Equal(t, "one\ntwo", area.TextValue())
	})

	t.Run("AllProviderActions", func(t *testing.T) {
		root := &contextProvider{}
		rasm.InitBase(root)

		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.WinW, ctx.WinH = 400, 600
		menu.Bind(ctx)
		ctx.Deliver(root, rasm.PointerEvent{N: &root.Base, Kind: rasm.EvContextClick})
		require.Equal(t, 1, ctx.PopupCount())
		require.Equal(t, "Last", rasm.As[*menu.Menu](ctx.Popup(0)).RowText(16))
	})

	t.Run("StandaloneValueMenu", func(t *testing.T) {
		value := slider.New("Value", 0.5, slider.Opt{})
		ctx := rasm.NewContext(column.New(column.Opt{}, value))

		defer ctx.Free()

		ctx.WinW, ctx.WinH = 400, 300
		ctx.Root.W, ctx.Root.H = ctx.WinW, ctx.WinH
		value.W, value.H = 120, 30

		rasm.Bind(ctx)
		menu.Bind(ctx)
		ctx.ContextMenu(10, 15, 0)
		require.Equal(t, 1, ctx.PopupCount())
		require.Same(t, value.BaseWidget(), ctx.Popup(0).Parent)
		require.Equal(t, "Copy Value", rasm.As[*menu.Menu](ctx.Popup(0)).RowText(0))

		ctx.ClosePopups()
		ctx.ContextMenu(10, 15, rasm.FromTouch)
		require.Equal(t, 1, ctx.PopupCount())
		require.Same(t, value.BaseWidget(), ctx.Popup(0).Parent)
	})

	t.Run("BindPreservesCustomContextClick", func(t *testing.T) {
		ctx := rasm.NewContext(column.New(column.Opt{}))
		defer ctx.Free()

		calls := 0

		rasm.BindEvent(ctx, rasm.BuiltinKind(rasm.EvContextClick), func(rasm.Event) { calls++ })
		menu.Bind(ctx)
		menu.Bind(ctx)
		ctx.Deliver(ctx.Root, rasm.PointerEvent{N: ctx.Root, Kind: rasm.EvContextClick})
		require.Equal(t, 1, calls)
	})
	t.Run("BindOnUnbind", func(t *testing.T) {
		root := column.New(column.Opt{})
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		calls := 0

		rasm.On(root, rasm.Handlers{Click: func() { calls++ }})
		menu.Bind(ctx)
		ctx.Deliver(root, rasm.ClickEvent{N: root.BaseWidget()})
		require.Equal(t, 1, calls)
		rasm.Unbind(ctx)
		ctx.Deliver(root, rasm.ClickEvent{N: root.BaseWidget()})
		require.Equal(t, 1, calls)

		menu.Bind(ctx)
		ctx.Deliver(root, rasm.ClickEvent{N: root.BaseWidget()})
		require.Equal(t, 2, calls)
	})
}

func clickAction(t *testing.T, s *coretest.Session, action string) {
	t.Helper()
	require.Equal(t, 1, s.Ctx.PopupCount())

	m := rasm.As[*menu.Menu](s.Ctx.Popup(0))
	for i := range m.RowCount() {
		if m.RowText(i) == action {
			r := m.RowRect(i)
			s.Click(r.Xmin+r.W()/2, r.Ymin+r.H()/2, 0)
			s.Frame()
			require.Zero(t, s.Ctx.PopupCount(), action)

			return
		}
	}

	t.Fatalf("missing action %q", action)
}
