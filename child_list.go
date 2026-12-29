// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "slices"

// ChildList holds a widget's dynamic children in order. Bind a named field with InitBase.
type ChildList struct {
	owner    *Base
	nodes    []*Base
	revision uint64
}

// AttachTo binds the list only during its owner's initialization.
func (l *ChildList) AttachTo(owner *Base) {
	if owner == nil || owner.children != attachingComponents {
		return
	}

	if owner.list != nil || l.owner != nil {
		panic("rasm: bind one ChildList per widget")
	}

	l.owner = owner
	owner.list = l
	owner.managed = true
}

// ChildCount returns the number of children in this list, excluding any fixed fields.
func (l *ChildList) ChildCount() int {
	if l == nil {
		return 0
	}

	return len(l.nodes)
}

// Child returns the concrete widget at i or nil outside this list.
func (l *ChildList) Child(i int) Widget {
	return l.ChildBase(i).Widget()
}

// ChildBase returns the node at i or nil outside this list.
func (l *ChildList) ChildBase(i int) *Base {
	if l == nil || i < 0 || i >= len(l.nodes) {
		return nil
	}

	return l.nodes[i]
}

// Add appends a child, moving an existing member to the end.
func (l *ChildList) Add(child Widget) bool {
	return l.AddAt(child, -1)
}

// AddAt inserts a child at a list index or appends it for an out-of-range index.
func (l *ChildList) AddAt(w Widget, index int) bool {
	return l.insert(w, index, nil)
}

// Replace installs a new child in a member's slot before the departing child's motion cleanup.
func (l *ChildList) Replace(previous, next Widget) bool {
	old := BaseOf(previous)
	if !l.bound() || old == nil || old.Detaching() || !slices.Contains(l.nodes, old) {
		return false
	}

	return l.insert(next, -1, old)
}

// Remove detaches a member after running its owner's cleanup hooks.
func (l *ChildList) Remove(w Widget) bool {
	child := BaseOf(w)
	if child == nil || child.Detaching() {
		return false
	}

	_, ok := l.detach(child, nil, nil)

	return ok
}

// Move reorders a member without detaching it or interrupting an edit.
func (l *ChildList) Move(w Widget, index int) bool {
	child := BaseOf(w)
	from := l.position(child)

	if from < 0 {
		return false
	}

	if index < 0 || index >= len(l.nodes) {
		index = len(l.nodes) - 1
	}

	if from == index {
		return true
	}

	if from < index {
		copy(l.nodes[from:index], l.nodes[from+1:index+1])
	} else {
		copy(l.nodes[index+1:from+1], l.nodes[index:from])
	}

	l.nodes[index] = child
	l.revision++

	invalidateReach(child)
	l.owner.Relayout()

	return true
}

func (l *ChildList) bound() bool {
	if l == nil || l.owner == nil || l.owner.list != l {
		return false
	}

	return !l.owner.freed && l.owner.children != attachingComponents && l.owner.children != probingChildren
}

func (l *ChildList) insertionIndex(i int) int {
	if i < 0 || i > len(l.nodes) {
		return len(l.nodes)
	}

	return i
}

func (l *ChildList) insert(w Widget, index int, old *Base) bool {
	if !l.bound() {
		return false
	}

	child := InitWidget(w)
	if !l.canAdd(child) {
		return false
	}

	n := l.owner
	if child.logicalParent() == n {
		return old == nil && l.Move(child, index)
	}

	previous, source := child.parent, child.ordinaryList()
	if previous != nil && source == nil {
		return false
	}

	if n.children == declaredChildren && !l.exposes(child, index, old) {
		return false
	}

	if c, ok := n.widget.(ChildAcceptor); ok && !c.Accept(child) {
		return false
	}

	if child.parent != previous || !l.canAdd(child) {
		return false
	}

	if source != nil {
		next := n.Ctx()
		owners, ok := source.detach(child, next, nil)

		if len(owners) != 0 {
			defer next.stopDepartedMotions(owners)
		}

		if !ok || !l.canAdd(child) {
			return false
		}
	}

	if old != nil {
		_, ok := l.detach(old, nil, child)

		return ok
	}

	l.nodes = slices.Insert(l.nodes, l.insertionIndex(index), child)
	l.revision++
	l.mount(child)
	n.Relayout()

	return true
}

func (l *ChildList) mount(child *Base) {
	child.parent = l.owner

	if ctx := l.owner.Ctx(); ctx != nil {
		ctx.mountTree(child)
	}
}

// Probe the mixed owner's read-only view before any mutation hooks or source cleanup.
func (l *ChildList) exposes(child *Base, index int, old *Base) bool {
	n := l.owner
	count := n.ChildCount()

	if old != nil {
		i := slices.Index(l.nodes, old)
		if i < 0 {
			return false
		}

		slot := n.ChildIndex(old)

		l.nodes[i] = child

		visible := n.ChildCount() == count && n.ChildBase(slot) == child

		l.nodes[i] = old

		return visible
	}

	i := l.insertionIndex(index)

	l.nodes = slices.Insert(l.nodes, i, child)

	visible := n.ChildCount() == count+1 && n.ChildIndex(child) >= 0

	l.nodes = slices.Delete(l.nodes, i, i+1)

	return visible
}

func (l *ChildList) canAdd(child *Base) bool {
	return l.bound() && child != nil && !child.freed && child.ctxRoot == nil && !l.owner.IsWithin(child)
}

func (l *ChildList) position(child *Base) int {
	if !l.bound() || child == nil || child.logicalParent() != l.owner {
		return -1
	}

	if child.parent != l.owner {
		if !slices.Contains(l.nodes, child) || !returnBody(child) {
			return -1
		}
	}

	return slices.Index(l.nodes, child)
}

// A same-context transfer must reconcile its original owners even if Detached redirects the child.
func (l *ChildList) detach(child *Base, next *Context, replacement *Base) ([]*Base, bool) {
	if l.position(child) < 0 {
		return nil, false
	}

	p := l.owner
	previous := child.detaching

	child.detaching = p

	defer func() { child.detaching = previous }()

	if c, ok := p.widget.(ChildDetacher); ok && previous != p {
		c.Detach(child)
	}

	if child.parent != p {
		return nil, false
	}

	ctx := child.Ctx()
	if ctx != nil {
		ctx.dropLift(child)
		ctx.forget(child)
		ctx.damageForget(child, nodeInPopup(p))
	}

	p.Relayout()

	if !l.vacate(child, replacement) {
		return nil, false
	}

	var owners []*Base

	if ctx != nil && ctx == next {
		owners = ctx.motionOwners(child)
		ctx.unmountFrames(child)
	} else {
		child.detachA11yLinks(child)

		if ctx != nil {
			ctx.stopTreeMotions(child)
		}
	}

	if c, ok := p.widget.(DetachObserver); ok {
		c.Detached(child)
	}

	return owners, replacement != nil || child.parent == nil && child.ctxRoot == nil
}

func (l *ChildList) vacate(child, replacement *Base) bool {
	i := slices.Index(l.nodes, child)
	if child.parent != l.owner || i < 0 {
		return false
	}

	if replacement != nil && (replacement.parent != nil || !l.canAdd(replacement)) {
		return false
	}

	child.parent = nil
	child.placement = absoluteBounds
	child.layoutGen = nil
	child.layoutHidden = false
	l.revision++

	if replacement == nil {
		l.nodes = slices.Delete(l.nodes, i, i+1)
	} else {
		l.nodes[i] = replacement
		l.mount(replacement)
	}

	return true
}
