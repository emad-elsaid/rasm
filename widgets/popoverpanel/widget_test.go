// SPDX-License-Identifier: GPL-3.0-or-later

package popoverpanel

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/text"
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

func TestPopoverPanel_Init(t *testing.T) {
	body := rasm.Init(&text.Text{Text: "Value"})
	owner := rasm.Init(&column.Column{Content: []rasm.Widget{body}})
	root := rasm.Init(&column.Column{Content: []rasm.Widget{owner}})
	s := coretest.New(root, 480, 360)

	defer s.Close()

	owner.SetItem(body, flex.Item{Grow: 3})
	s.Frame()

	stack := &s.Ctx.Popups

	t.Run("failed open preserves existing popups and detached body", func(t *testing.T) {
		current := rasm.Init(&text.Text{Text: "Current"})
		stack.Open(current, owner, nil)

		defer stack.CloseAll()

		label := rasm.Init(&text.Text{Text: "Keep"})
		detached := rasm.Init(&column.Column{Content: []rasm.Widget{label}})
		popup := rasm.Init(&PopoverPanel{Owner: &owner.Base, Body: &detached.Base})
		stack.Open(popup, owner, nil)
		require.Equal(t, 1, stack.Len())
		require.Same(t, &current.Base, stack.At(0))

		popup.Free()
		require.Same(t, label, detached.Child(0))
		require.Nil(t, detached.ParentWidget())

		stack.Open(rasm.Init(&PopoverPanel{Owner: &owner.Base, Body: &body.Base}), root, nil)
		require.Equal(t, 1, stack.Len())
		require.Same(t, &current.Base, stack.At(0))
		require.Same(t, owner, body.ParentWidget())
	})

	t.Run("dismissal callback can invalidate the pending borrow", func(t *testing.T) {
		child := rasm.Init(&text.Text{Text: "Removed"})
		owner.Add(child)

		current := &dismissPopup{onDestroy: func() { owner.Remove(child) }}
		rasm.InitBase(current)
		stack.Open(current, owner, nil)
		stack.Open(rasm.Init(&PopoverPanel{Owner: &owner.Base, Body: &child.Base}), owner, nil)
		require.Zero(t, stack.Len())
		require.Nil(t, child.ParentWidget())
	})

	t.Run("opening invalidates the empty panel measurement", func(t *testing.T) {
		popup := rasm.Init(&PopoverPanel{Owner: &owner.Base, Body: &body.Base})
		rd := rasm.RendererOf(owner)
		_, empty := rasm.Natural(popup, rd)
		stack.Open(popup, owner, nil)

		defer stack.CloseAll()

		_, height := rasm.Natural(popup, rd)
		require.Greater(t, height, empty)
	})

	t.Run("rejected anchor leaves body in place", func(t *testing.T) {
		popup := rasm.Init(&PopoverPanel{Owner: &owner.Base, Body: &body.Base})
		stack.Open(popup, rasm.Init(&text.Text{Text: "Detached"}), nil)
		require.Zero(t, stack.Len())
		require.Same(t, owner, body.ParentWidget())
		require.Zero(t, popup.ChildCount())
	})

	t.Run("an open panel cannot become an ordinary child", func(t *testing.T) {
		other := rasm.Init(&column.Column{})
		root.Add(other)

		defer other.Free()

		popup := rasm.Init(&PopoverPanel{Owner: &owner.Base, Body: &body.Base})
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

	t.Run("removing owner dismisses nested popups and preserves layout rules", func(t *testing.T) {
		popup := rasm.Init(&PopoverPanel{Owner: &owner.Base, Body: &body.Base})
		stack.Open(popup, owner, nil)
		require.Same(t, popup, body.ParentWidget())
		require.Same(t, body, popup.Child(0))

		nested := rasm.Init(&text.Text{Text: "Nested"})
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
		rasm.InitBase(child)

		source := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		root.Add(source)

		defer source.Free()

		popup := rasm.Init(&PopoverPanel{Owner: &source.Base, Body: &child.Base})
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
		rasm.InitBase(child)

		label := rasm.Init(&text.Text{Text: "Keep"})
		child.Add(label)

		source := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		root.Add(source)

		defer source.Free()

		stack.Open(rasm.Init(&PopoverPanel{Owner: &source.Base, Body: &child.Base}), source, nil)
		require.True(t, s.Ctx.TakeFocus(child))

		child.onClear = child.Free

		stack.CloseAll()
		require.Nil(t, child.onClear)
		require.Same(t, child, source.Child(0))
		require.Same(t, source, child.ParentWidget())
		require.Zero(t, child.destroyed)
		require.Same(t, label, child.Child(0))

		stack.Open(rasm.Init(&PopoverPanel{Owner: &source.Base, Body: &child.Base}), source, nil)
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
		rasm.InitBase(child)

		source := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		root.Add(source)

		popup := rasm.Init(&PopoverPanel{Owner: &source.Base, Body: &child.Base})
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
		child := rasm.Init(&text.Text{Text: "Body"})
		source := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		root.Add(source)

		defer source.Free()

		s.Frame()

		want := child.LayoutRect

		for _, op := range []string{"Move", "AddAt"} {
			t.Run(op, func(t *testing.T) {
				stack.Open(rasm.Init(&PopoverPanel{Owner: &source.Base, Body: &child.Base}), source, nil)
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
		child := rasm.Init(&text.Text{Text: "Body"})
		old := rasm.Init(&text.Text{Text: "Old"})
		source := rasm.Init(&column.Column{Content: []rasm.Widget{child, old}})
		root.Add(source)

		defer source.Free()

		stack.Open(rasm.Init(&PopoverPanel{Owner: &source.Base, Body: &child.Base}), source, nil)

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
				child := rasm.Init(&text.Text{Text: "Body"})
				other := rasm.Init(&text.Text{Text: "Other"})
				source := rasm.Init(&column.Column{Content: []rasm.Widget{child, other}})
				root.Add(source)

				defer source.Free()

				source.SetItem(child, flex.Item{Grow: 3})

				popup := rasm.Init(&PopoverPanel{Owner: &source.Base, Body: &child.Base})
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
		child := rasm.Init(&text.Text{Text: "Move"})
		source := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		root.Add(source)

		popup := rasm.Init(&PopoverPanel{Owner: &source.Base, Body: &child.Base})
		stack.Open(popup, source, nil)
		require.Same(t, popup, child.ParentWidget())

		nested := rasm.Init(&PopoverPanel{Owner: &popup.Base, Body: &child.Base})
		stack.Open(nested, popup, nil)
		require.Equal(t, 1, stack.Len())
		require.True(t, root.Add(child))
		require.Zero(t, source.ChildCount())
		require.Zero(t, nested.ChildCount())
		require.Zero(t, stack.Len())
		require.Same(t, root, child.ParentWidget())
	})
}
