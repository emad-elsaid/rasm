// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"slices"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

type rowOwner struct {
	rasm.Base
	rasm.Container

	rows rasm.ChildList
}

type insertDuringBinding struct{ owner *rowOwner }

type fixedRows struct {
	rowOwner

	title inlineButton
}

type paneOwner struct {
	rasm.Base

	left, right inlineButton
	controls    rasm.ChildList
	events      []string
}

func (w *rowOwner) Init() {
	rasm.InitBase(w, &w.rows, w.Component())
}

func (w *rowOwner) addRow(child rasm.Widget) bool {
	return w.rows.Add(child)
}

func (part insertDuringBinding) AttachTo(*rasm.Base) {
	part.owner.Add(&inlineButton{})
}

func (w *fixedRows) Init() {
	rasm.InitBase(w, &w.rows)
}

func (*fixedRows) ChildCount() int {
	return 1
}

func (w *fixedRows) Child(i int) rasm.Widget {
	if i == 0 {
		return &w.title
	}

	return nil
}

func (w *paneOwner) Init() {
	rasm.InitBase(w, &w.controls)
}

func (w *paneOwner) ChildCount() int {
	return 2 + w.controls.ChildCount()
}

func (w *paneOwner) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &w.left
	case w.ChildCount() - 1:
		return &w.right
	}

	return w.controls.Child(i - 1)
}

func (w *paneOwner) Accept(child *rasm.Base) bool {
	w.events = append(w.events, "accept")

	return child.Enabled()
}

func (w *paneOwner) Detach(child *rasm.Base) {
	if w.Ctx() != nil && child.Detaching() && child.ParentWidget() == w && child.Ctx().Focus == child {
		w.events = append(w.events, "detach while focused")
	}
}

func (w *paneOwner) Detached(child *rasm.Base) {
	if w.Ctx() != nil && child.Parent() == nil && w.Ctx().Focus == nil && w.ChildIndex(child) < 0 {
		w.events = append(w.events, "detached after cleanup")
	}
}

func TestChildList_Add(t *testing.T) {
	t.Run("a component cannot claim the list before its owner finishes binding", func(t *testing.T) {
		w := &rowOwner{}
		rasm.InitBase(w, w.Component(), insertDuringBinding{w}, &w.rows)
		require.Zero(t, w.ChildCount())
		require.True(t, w.addRow(&inlineButton{}))
	})

	t.Run("promoted insertion cannot detach an unrepresented child", func(t *testing.T) {
		w := &fixedRows{}
		w.Init()

		field := rasm.Init(&textfield.TextField{Text: "draft"})
		source := rasm.Init(&column.Column{Content: []rasm.Widget{field}})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{source, w}}), 240, 100)

		defer s.Close()

		field.Activate()

		edit := field.Edit
		require.NotNil(t, edit)
		require.False(t, w.addRow(field))
		require.Same(t, source, field.ParentWidget())
		require.Same(t, field, source.Child(0))
		require.Same(t, &field.Base, s.Focus())
		require.Same(t, edit, field.Edit)
		require.Zero(t, w.rows.ChildCount())
	})

	t.Run("literal insertion and remount initialize once", func(t *testing.T) {
		w := &rowOwner{}
		w.Init()

		child := &inlineButton{}
		require.True(t, w.rows.Add(child))
		require.Same(t, child, w.Child(0))
		require.True(t, w.rows.Remove(child))

		parent := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		require.Same(t, parent, child.ParentWidget())
		require.Equal(t, 1, child.inits)
	})

	t.Run("only the bound list can change membership", func(t *testing.T) {
		w := &rowOwner{}
		w.Init()

		child, other := newCounterButton(), newDot()
		require.True(t, w.rows.Add(child))
		require.Same(t, child, w.Child(0))
		require.Same(t, w, child.ParentWidget())
		require.Nil(t, w.rows.Child(-1))
		require.Nil(t, w.rows.Child(1))

		var rogue rasm.ChildList

		rogue.AttachTo(&w.Base)
		rasm.InitBase(w, &rogue)

		copied := w.rows

		for _, invalid := range []*rasm.ChildList{&rogue, &copied} {
			require.False(t, invalid.Add(other))
			require.False(t, invalid.Move(child, 0))
			require.False(t, invalid.Remove(child))
		}

		destination := &rowOwner{}
		destination.Init()
		require.False(t, destination.rows.Add(child))
		require.False(t, rasm.Init(&column.Column{}).Add(child))

		require.False(t, w.Add(other))
		require.False(t, w.AddAt(other, 0))
		require.False(t, w.Move(child, 1))
		require.Nil(t, rasm.Replace(w, child, other))
		w.Remove(child)
		child.Free()
		require.Same(t, w, child.ParentWidget())
		require.Same(t, child, w.Child(0))

		require.True(t, w.rows.Remove(child))
		require.True(t, destination.rows.Add(child))
		require.Same(t, destination, child.ParentWidget())
	})

	t.Run("validation precedes detachment", func(t *testing.T) {
		w := &paneOwner{}
		w.Init()

		rejected := newCounterButton()
		rejected.SetEnabled(false)

		parent := rasm.Init(&column.Column{Content: []rasm.Widget{rejected, w}})
		root := rasm.Init(&column.Column{Content: []rasm.Widget{parent}})
		s := coretest.New(root, 240, 100)

		defer s.Close()

		header := newCounterButton()
		s.Ctx.SetHeader(header)

		for _, child := range []rasm.Widget{nil, (*dot)(nil), &dot{}, w, parent, root, header, &w.left, rejected} {
			require.False(t, w.controls.Add(child))
		}

		require.Same(t, parent, rejected.ParentWidget())
		require.Equal(t, []string{"accept"}, w.events)
		require.Zero(t, w.controls.ChildCount())
		require.Same(t, &w.right, w.Base.Child(1))
	})
}

func TestChildList_Replace(t *testing.T) {
	w := &paneOwner{}
	w.Init()

	old, next := &textfield.TextField{Text: "draft"}, newDot()
	source := rasm.Init(&column.Column{Content: []rasm.Widget{next}})

	require.True(t, w.controls.Add(old))

	s := coretest.New(&column.Column{Content: []rasm.Widget{w, source}}, 240, 100)
	defer s.Close()

	old.Activate()
	next.SetEnabled(false)
	require.False(t, w.controls.Replace(old, next))
	require.Same(t, source, next.ParentWidget())
	require.Same(t, &old.Base, s.Focus())
	require.Same(t, old, w.Child(1))

	next.SetEnabled(true)
	require.False(t, w.controls.Replace(&w.left, next))
	require.False(t, w.controls.Replace(old, &w.right))
	require.True(t, w.controls.Replace(old, next))

	require.Nil(t, s.Focus())
	require.Nil(t, old.Parent())
	require.Zero(t, source.ChildCount())
	require.Same(t, w, next.ParentWidget())
	require.Equal(t, []rasm.Widget{&w.left, next, &w.right}, slices.Collect(w.Children()))
	require.Equal(t, []string{"accept", "accept", "accept", "detach while focused", "detached after cleanup"}, w.events)
}

func TestChildList_Move(t *testing.T) {
	w := &paneOwner{}
	w.Init()

	s := coretest.New(w, 240, 100)

	defer s.Close()

	field, extra := rasm.Init(&textfield.TextField{Text: "draft"}), newDot()
	previous := rasm.Init(&column.Column{Content: []rasm.Widget{field}})
	require.True(t, w.controls.Add(field))
	require.Zero(t, previous.ChildCount())
	require.True(t, w.controls.AddAt(extra, 0))
	require.Same(t, &extra.Base, w.ChildBase(1))
	require.Same(t, field, w.controls.Child(1))

	field.Activate()

	edit := field.Edit
	require.NotNil(t, edit)

	require.True(t, w.controls.Move(field, 0))
	require.False(t, w.controls.Move(&w.right, 0))
	require.False(t, w.controls.Remove(&w.left))
	require.Equal(t, []rasm.Widget{&w.left, field, extra, &w.right}, slices.Collect(w.Children()))

	field.Free()
	require.Same(t, &field.Base, s.Focus())
	require.Same(t, edit, field.Edit)

	require.True(t, w.controls.Remove(field))
	require.Nil(t, s.Focus())
	require.Nil(t, field.Edit)
	require.Nil(t, field.Ctx())
	require.Equal(t, []string{"accept", "accept", "detach while focused", "detached after cleanup"}, w.events)
	require.Equal(t, []rasm.Widget{&w.left, extra, &w.right}, slices.Collect(w.Children()))
}

func TestChildList_Remove(t *testing.T) {
	t.Run("animation cleanup removing its row cannot skip the next row", func(t *testing.T) {
		w := &paneOwner{}
		w.Init()

		first, second := newDot(), newDot()
		require.True(t, w.controls.Add(first))
		require.True(t, w.controls.Add(second))

		root := rasm.Init(&column.Column{Content: []rasm.Widget{w}})
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		opts := anim.DefaultMotionVars()

		opts.Cleanup = func() { w.controls.Remove(first) }
		anim.Setter(first.SetHeight).To(3).Options(opts).Play(first.AnimationPlayer()).Release()
		anim.Setter(second.SetHeight).To(3).Repeat(-1).Play(second.AnimationPlayer()).Release()
		require.True(t, ctx.Playback.Active())

		root.Remove(w)
		require.Nil(t, first.Parent())
		require.Same(t, second, w.controls.Child(0))
		require.False(t, ctx.Playback.Active())
	})

	t.Run("borrowing preserves owner control", func(t *testing.T) {
		w := &rowOwner{}
		w.Init()

		body := newCounterButton()
		require.True(t, w.rows.Add(body))

		s := coretest.New(w, 240, 100)

		defer s.Close()

		panel := rasm.Init(&popoverpanel.PopoverPanel{Owner: &w.Base, Body: &body.Base})
		s.Ctx.Popups.Open(panel, w, nil)
		require.Same(t, panel, body.ParentWidget())
		require.False(t, rasm.Init(&column.Column{}).Add(body))
		panel.Remove(body)
		body.Free()
		require.Same(t, body, panel.Child(0))

		require.True(t, w.rows.Remove(body))
		require.Zero(t, s.Ctx.Popups.Len())
		require.Nil(t, body.Parent())
		require.Zero(t, w.ChildCount())
	})

	t.Run("owner teardown visits fixed and dynamic children once", func(t *testing.T) {
		w := &paneOwner{}
		w.Init()

		child, retained := &inlineButton{}, &inlineButton{}
		child.Init()
		retained.Init()

		retained.Retained = true

		require.True(t, w.controls.Add(child))
		require.True(t, w.controls.Add(retained))

		w.Free()
		require.Zero(t, w.controls.ChildCount())
		require.Nil(t, child.Parent())
		require.Nil(t, retained.Parent())
		require.Same(t, w, w.left.ParentWidget())

		require.Equal(t, 1, w.left.destructions)
		require.Equal(t, 1, child.destructions)
		require.Equal(t, 1, w.right.destructions)
		require.Zero(t, retained.destructions)
		require.Equal(t, []string{"accept", "accept"}, w.events)
	})
}
