// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type customFixture struct {
	Base
	CustomState
	viewer *scrollTestWidget
}

func newCustomFixture() *customFixture {
	w := &customFixture{}
	InitBase(w, &w.CustomState)
	w.Meta.Flags = ClsInteractive | ClsButtons

	return w
}

func (w *customFixture) Destroy() {
	w.Unregister()
}

func (w *customFixture) TouchMode() int {
	return TouchModeScroll
}

func (w *customFixture) RunCustomFrame() {}

func (w *customFixture) Wheel(e *InputEvent) int {
	return DispatchCustomEvent(&w.Base, &CustomEvent{Type: CustomWheel}, e.X, e.Y)
}

func (w *customFixture) HandleCustomEvent(e *CustomEvent) int {
	if e.Type != CustomWheel {
		return 0
	}
	w.viewer.Scroll += 5

	return 1
}

func TestNonCustomTouchMode(t *testing.T) {
	require.Equal(t, TouchModeScroll, customTouchMode(newTestStack().BaseWidget()))
}

func TestOwnCustomsSkipsForeignAndFreedNodes(t *testing.T) {
	rootA := newTestStack().BaseWidget()
	ctxA := NewContext(rootA)
	defer ctxA.Free()
	rootB := newTestStack().BaseWidget()
	ctxB := NewContext(rootB)
	defer ctxB.Free()
	before := len(customsSnapshot())
	na, nb := newCustomFixture().BaseWidget(), newCustomFixture().BaseWidget()
	require.Equal(t, before+2, len(customsSnapshot()), "both nodes are registered")
	rootA.Add(na)
	rootB.Add(nb)

	require.Equal(t, []*CustomState{customOf(na)}, ctxA.ownCustoms())
	require.Equal(t, []*CustomState{customOf(nb)}, ctxB.ownCustoms())
	na.Free()
	require.Empty(t, ctxA.ownCustoms())
	nb.Free()
	require.Equal(t, before, len(customsSnapshot()), "freeing removes the registry entries")
	require.Empty(t, ctxB.ownCustoms())
}

func TestCustomFreeClearsRegistrySlot(t *testing.T) {
	a, b := newCustomFixture().BaseWidget(), newCustomFixture().BaseWidget()
	before := len(customsSnapshot())
	a.Free()
	b.Free()
	require.Equal(t, before-2, len(customsSnapshot()))
	customsMu.Lock()
	defer customsMu.Unlock()

	for _, c := range customs[len(customs):cap(customs)] {
		require.Nil(t, c, "vacated registry slots hold no pointer")
	}
}
