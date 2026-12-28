// SPDX-License-Identifier: GPL-3.0-or-later

package popoverpanel

import (
	"image"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/codeview"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/disclosure"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/emad-elsaid/rasm/widgets/markdown"
	"github.com/emad-elsaid/rasm/widgets/nodeeditor"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/screen"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/sidebar"
	"github.com/emad-elsaid/rasm/widgets/sidetabs"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/timeline"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
	"github.com/stretchr/testify/require"
)

type dismissPopup struct {
	rasm.Base
	onDestroy func()
}

func (p *dismissPopup) Destroy() {
	p.onDestroy()
}

type editBody struct {
	rasm.Base
	rasm.Container
	onClear   func()
	destroyed int
}

func (b *editBody) Destroy() {
	b.destroyed++
}

func (b *editBody) ClearEdit() {
	if fn := b.onClear; fn != nil {
		b.onClear = nil

		fn()
	}
}

func TestPopoverPanel_BorrowedBody(t *testing.T) {
	t.Run("motion cleanup cannot borrow during context shutdown", func(t *testing.T) {
		body := text.New("Body", text.Opt{})
		owner := column.New(column.Opt{}, body)
		s := coretest.New(owner, 320, 200)
		s.Frame()

		popup := New(&owner.Base, &body.Base)
		called := false
		opts := anim.DefaultMotionVars()

		opts.Cleanup = func() {
			called = true

			s.Ctx.Popups.Open(popup, owner, nil)
		}
		anim.Setter(body.SetHeight).To(3).Options(opts).Play(body.AnimationPlayer()).Release()
		s.Close()

		require.True(t, called)
		require.Zero(t, s.Ctx.Popups.Len())
		require.Same(t, owner, body.ParentWidget())
		require.Nil(t, popup.Parent())
		require.Zero(t, popup.ChildCount())
	})

	packed := frame.New(text.New("Body", text.Opt{}))
	packed.SetChildLayout(packed.Child(0), frame.Item{Manager: frame.GeomPack})

	tracks := timeline.New(timeline.Opt{})
	tracks.SetEvents([]timeline.Event{{Child: text.New("Body", text.Opt{}), Duration: 1}})

	node := graphnode.New("Node", graphnode.Opt{Body: text.New("Body", text.Opt{})})
	node.SetGeometry(rasm.Geom{Reqh: 50})

	region := area.New("Editor", text.New("Body", text.Opt{Events: true}), area.Opt{})
	content := text.New("Preview", text.Opt{})
	preview := New(nil, &content.Base)
	preview.Add(content)

	panes := split.New(text.New("Left", text.Opt{}), text.New("Right", text.Opt{}), split.Opt{Resizable: true})
	strip := sidetabs.New([]sidetabs.SideTab{{Title: "Page"}}, sidetabs.Opt{})
	picker := colorpicker.New(swatch.New("", colors.Color{}, swatch.Opt{}))
	browser := filebrowser.New(t.TempDir(), filebrowser.Opt{})

	defer browser.Free()

	for name, body := range map[string]*rasm.Base{
		"area":        area.New("Editor", text.New("Body", text.Opt{}), area.Opt{}).ChildBase(0),
		"button":      button.New("Go", button.Opt{}).ChildBase(0),
		"picker":      &picker.Circle.Base,
		"value strip": &picker.ValueStrip.Base,
		"browser":     browser.ChildBase(0),
		"file list":   &browser.List().Base,
		"markdown":    markdown.New("Body", markdown.Opt{}).ChildBase(0),
		"preview":     preview.ChildBase(0),
		"split":       &panes.Divider().Base,
		"sidetabs":    strip.ChildBase(1),
		"frame":       packed.ChildBase(0),
		"nodeeditor":  nodeeditor.New(nodeeditor.Opt{}, node).ChildBase(0),
		"screen":      screen.New(screen.Opt{}, region).ChildBase(0),
		"scroll":      scroll.New(text.New("Body", text.Opt{}), scroll.Opt{Height: 160}).ChildBase(0),
		"sidebar":     sidebar.New(sidebar.Opt{}, text.New("Body", text.Opt{})).ChildBase(0),
		"timeline":    tracks.ChildBase(1),
		"caption":     tracks.ChildBase(0),
		"panel":       panel.New("Title", panel.Opt{}, text.New("Body", text.Opt{})).ChildBase(0),
		"disclosure":  disclosure.New("Title", disclosure.Opt{}, text.New("Body", text.Opt{})).ChildBase(0),
		"codeview":    codeview.New("value", codeview.Opt{}).ChildBase(0),
		"tooltip":     tooltip.New(text.New("Body", text.Opt{})).ChildBase(0),
	} {
		t.Run(name, func(t *testing.T) {
			owner := body.Parent()
			body.SetEvents(true)

			s := coretest.New(owner, 480, 320)
			defer s.Close()

			s.Frame()

			original := body.LayoutRect
			popup := New(owner, body)

			popup.Placement().AtX, popup.Placement().AtY = 32, 48
			s.Ctx.Popups.Open(popup, owner, nil)
			require.True(t, body.Borrowed())

			bounds := body.LayoutRect
			require.NotEqual(t, original, bounds)
			require.False(t, rasm.Hit(owner, body.X+1, body.Y+1).IsWithin(body))

			var frame, draws []*rasm.Base

			s.Ctx.Trace = &rasm.Trace{Draw: func(n *rasm.Base, _ image.Rectangle) {
				if n.IsWithin(body) {
					draws = append(draws, n)
				}
			}}

			owner.Relayout()
			s.Frame()
			require.Equal(t, bounds, body.LayoutRect)
			require.NotEmpty(t, draws)

			frame, draws = draws, nil

			coretest.Frame(s.Ctx.RD, 480, 320)
			rasm.DrawTree(popup, s.Ctx.RD)
			s.Ctx.RD.EndFrame()
			require.Equal(t, draws, frame)

			s.Ctx.Popups.CloseAll()
			s.Frame()
			require.False(t, body.Borrowed())
			require.Equal(t, original, body.LayoutRect)
		})
	}
}

func TestNew(t *testing.T) {
	body := text.New("Value", text.Opt{})
	owner := column.New(column.Opt{}, body)
	root := column.New(column.Opt{}, owner)
	s := coretest.New(root, 480, 360)

	defer s.Close()

	owner.SetItem(body, flex.Item{Grow: 3})
	s.Frame()

	stack := &s.Ctx.Popups

	t.Run("failed open preserves existing popups and detached body", func(t *testing.T) {
		current := text.New("Current", text.Opt{})
		stack.Open(current, owner, nil)

		defer stack.CloseAll()

		label := text.New("Keep", text.Opt{})
		detached := column.New(column.Opt{}, label)
		popup := New(&owner.Base, &detached.Base)
		stack.Open(popup, owner, nil)
		require.Equal(t, 1, stack.Len())
		require.Same(t, &current.Base, stack.At(0))

		popup.Free()
		require.Same(t, label, detached.Child(0))
		require.Nil(t, detached.ParentWidget())

		stack.Open(New(&owner.Base, &body.Base), root, nil)
		require.Equal(t, 1, stack.Len())
		require.Same(t, &current.Base, stack.At(0))
		require.Same(t, owner, body.ParentWidget())
	})

	t.Run("dismissal callback can invalidate the pending borrow", func(t *testing.T) {
		child := text.New("Removed", text.Opt{})
		owner.Add(child)

		current := &dismissPopup{onDestroy: func() { owner.Remove(child) }}
		rasm.InitBase(current)
		stack.Open(current, owner, nil)
		stack.Open(New(&owner.Base, &child.Base), owner, nil)
		require.Zero(t, stack.Len())
		require.Nil(t, child.ParentWidget())
	})

	t.Run("opening invalidates the empty panel measurement", func(t *testing.T) {
		popup := New(&owner.Base, &body.Base)
		rd := rasm.RendererOf(owner)
		_, empty := rasm.Natural(popup, rd)
		stack.Open(popup, owner, nil)

		defer stack.CloseAll()

		_, height := rasm.Natural(popup, rd)
		require.Greater(t, height, empty)
	})

	t.Run("rejected anchor leaves body in place", func(t *testing.T) {
		popup := New(&owner.Base, &body.Base)
		stack.Open(popup, text.New("Detached", text.Opt{}), nil)
		require.Zero(t, stack.Len())
		require.Same(t, owner, body.ParentWidget())
		require.Zero(t, popup.ChildCount())
	})

	t.Run("an open panel cannot become an ordinary child", func(t *testing.T) {
		other := column.New(column.Opt{})
		root.Add(other)

		defer other.Free()

		popup := New(&owner.Base, &body.Base)
		stack.Open(popup, owner, nil)

		owner.Remove(popup)
		require.Same(t, &owner.Base, stack.Owner(0))

		require.False(t, other.Add(popup))
		require.Same(t, &owner.Base, stack.Owner(0))
		require.Zero(t, other.ChildCount())

		stack.CloseAll()
		require.Same(t, body, owner.Child(0))
		require.Same(t, owner, body.ParentWidget())
	})

	t.Run("freeing a modal panel releases capture and its own child", func(t *testing.T) {
		child := &editBody{}
		rasm.InitBase(child, child.Component())

		panel := New(nil, &child.Base)
		require.True(t, panel.Add(child))
		s.Ctx.BeginModal(panel)
		require.Same(t, &panel.Base, s.Ctx.Modal)
		require.Zero(t, stack.Len())

		panel.Free()
		require.Nil(t, s.Ctx.Modal)
		require.Nil(t, panel.Parent())
		require.Equal(t, 1, child.destroyed)
	})

	t.Run("freeing an open panel returns its retained body", func(t *testing.T) {
		child := &editBody{}
		rasm.InitBase(child, child.Component())

		child.Retained = true

		source := column.New(column.Opt{}, child)
		root.Add(source)

		defer source.Free()
		defer child.Free()
		defer stack.CloseAll()

		outer := text.New("Outer", text.Opt{})
		stack.Open(outer, root, nil)

		panel := New(&source.Base, &child.Base)
		stack.Open(panel, source, outer)
		stack.Open(text.New("Nested", text.Opt{}), child, nil)
		require.Equal(t, 3, stack.Len())

		panel.Free()
		require.Same(t, source, child.ParentWidget())
		require.Equal(t, 1, stack.Len())
		require.Same(t, &outer.Base, stack.At(0))
		require.Nil(t, panel.Parent())
		require.Zero(t, panel.ChildCount())
		require.Same(t, child, source.Child(0))
		require.Zero(t, child.destroyed)

		closing := New(&source.Base, &child.Base)
		stack.Open(closing, source, outer)
		require.True(t, s.Ctx.TakeFocus(child))

		child.onClear = closing.Free

		stack.CloseAfter(outer)
		require.Nil(t, child.onClear)
		require.Same(t, source, child.ParentWidget())
	})

	t.Run("removing owner dismisses nested popups and preserves layout rules", func(t *testing.T) {
		popup := New(&owner.Base, &body.Base)
		stack.Open(popup, owner, nil)
		require.Same(t, popup, body.ParentWidget())
		require.Same(t, body, popup.Child(0))

		nested := text.New("Nested", text.Opt{})
		stack.Open(nested, body, nil)
		s.Frame()
		require.Equal(t, 2, stack.Len())

		root.Remove(owner)
		require.Zero(t, stack.Len())
		require.Nil(t, nested.ParentWidget())
		require.Zero(t, popup.ChildCount())
		require.Same(t, owner, body.ParentWidget())
		require.Same(t, body, owner.Child(0))
		require.InDelta(t, 3, owner.Item(body).Grow, 0)
	})

	t.Run("removal during focus cleanup cannot split ownership", func(t *testing.T) {
		child := &editBody{}
		rasm.InitBase(child, child.Component())

		source := column.New(column.Opt{}, child)
		root.Add(source)

		defer source.Free()

		popup := New(&source.Base, &child.Base)
		stack.Open(popup, source, nil)
		require.True(t, s.Ctx.TakeFocus(child))

		called := false

		child.onClear = func() {
			called = true

			source.Remove(child)
		}

		stack.CloseAll()
		require.True(t, called)
		require.Zero(t, popup.ChildCount())
		require.Same(t, child, source.Child(0))
		require.Same(t, source, child.ParentWidget())
	})

	t.Run("free during focus cleanup cannot finalize a returning body", func(t *testing.T) {
		child := &editBody{}
		rasm.InitBase(child, child.Component())

		label := text.New("Keep", text.Opt{})
		child.Add(label)

		source := column.New(column.Opt{}, child)
		root.Add(source)

		defer source.Free()

		stack.Open(New(&source.Base, &child.Base), source, nil)
		require.True(t, s.Ctx.TakeFocus(child))

		child.onClear = child.Free

		stack.CloseAll()
		require.Nil(t, child.onClear)
		require.Same(t, child, source.Child(0))
		require.Same(t, source, child.ParentWidget())
		require.Zero(t, child.destroyed)
		require.Same(t, label, child.Child(0))

		stack.Open(New(&source.Base, &child.Base), source, nil)
		require.True(t, s.Ctx.TakeFocus(child))

		child.onClear = child.Free
		child.Free()
		require.Zero(t, stack.Len())
		require.Zero(t, source.ChildCount())
		require.Equal(t, 1, child.destroyed)
		require.Nil(t, label.Parent())
	})

	t.Run("freeing the owner during focus cleanup leaves the body detached", func(t *testing.T) {
		child := &editBody{}
		rasm.InitBase(child, child.Component())

		source := column.New(column.Opt{}, child)
		root.Add(source)

		popup := New(&source.Base, &child.Base)
		stack.Open(popup, source, nil)
		require.True(t, s.Ctx.TakeFocus(child))

		child.onClear = source.Free

		stack.CloseAll()
		require.Zero(t, source.ChildCount())
		require.Zero(t, popup.ChildCount())
		require.Equal(t, 1, child.destroyed)
		require.Nil(t, child.Parent())
	})

	t.Run("same slot restores owner bounds", func(t *testing.T) {
		child := text.New("Body", text.Opt{})
		source := column.New(column.Opt{}, child)
		root.Add(source)

		defer source.Free()

		s.Frame()

		want := child.LayoutRect

		for _, op := range []string{"Move", "AddAt"} {
			t.Run(op, func(t *testing.T) {
				stack.Open(New(&source.Base, &child.Base), source, nil)
				s.Frame()
				require.NotEqual(t, want, child.LayoutRect)

				if op == "Move" {
					require.True(t, source.Move(child, 0))
				} else {
					require.True(t, source.AddAt(child, 0))
				}

				require.Zero(t, stack.Len())
				s.Frame()
				require.Equal(t, want, child.LayoutRect)
			})
		}
	})

	t.Run("replacing a sibling keeps the borrowed slot", func(t *testing.T) {
		child := text.New("Body", text.Opt{})
		old := text.New("Old", text.Opt{})
		source := column.New(column.Opt{}, child, old)
		root.Add(source)

		defer source.Free()

		stack.Open(New(&source.Base, &child.Base), source, nil)

		next := &text.Text{Text: "Next"}
		require.Same(t, next, rasm.Replace(source, old, next))
		require.Same(t, child, source.Child(0))
		require.Same(t, next, source.Child(1))
		require.Same(t, &next.Base, next.OwnerBase())
		require.Same(t, stack.At(0), child.Parent())

		stack.CloseAll()
		require.Same(t, source, child.ParentWidget())
	})

	t.Run("owner operations on a borrowed slot", func(t *testing.T) {
		for _, op := range []string{"Move", "AddAt", "Remove"} {
			t.Run(op, func(t *testing.T) {
				child := text.New("Body", text.Opt{})
				other := text.New("Other", text.Opt{})
				source := column.New(column.Opt{}, child, other)
				root.Add(source)

				defer source.Free()

				source.SetItem(child, flex.Item{Grow: 3})

				popup := New(&source.Base, &child.Base)
				stack.Open(popup, source, nil)

				defer stack.CloseAll()

				require.Same(t, popup, child.ParentWidget())
				require.False(t, root.Move(child, 0))
				require.Equal(t, 1, stack.Len())

				switch op {
				case "Move":
					require.True(t, source.Move(source.Child(0), 1))
				case "AddAt":
					require.True(t, source.AddAt(source.Child(0), 1))
				case "Remove":
					source.Remove(source.Child(0))
				}

				require.Zero(t, stack.Len())
				require.Same(t, other, source.Child(0))

				if op == "Remove" {
					require.Nil(t, child.ParentWidget())
					require.Equal(t, 1, source.ChildCount())

					return
				}

				require.Same(t, source, child.ParentWidget())
				require.Same(t, child, source.Child(1))
				require.InDelta(t, 3, source.Item(child).Grow, 0)
			})
		}
	})

	t.Run("moving the borrowed child removes the original slot", func(t *testing.T) {
		child := text.New("Move", text.Opt{})
		source := column.New(column.Opt{}, child)
		root.Add(source)

		popup := New(&source.Base, &child.Base)
		stack.Open(popup, source, nil)
		require.Same(t, popup, child.ParentWidget())

		nested := New(&popup.Base, &child.Base)
		stack.Open(nested, popup, nil)
		require.Equal(t, 1, stack.Len())
		require.True(t, root.Add(child))
		require.Zero(t, source.ChildCount())
		require.Zero(t, nested.ChildCount())
		require.Zero(t, stack.Len())
		require.Same(t, root, child.ParentWidget())
	})
}
