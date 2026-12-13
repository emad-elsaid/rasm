// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"sync"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

// Two independent contexts may create, render and free custom nodes on
// their own goroutines: the shared registry is read through locked
// snapshots and a frame walk never touches another context's nodes.
func TestCustomNodesAcrossContextsAreRaceFree(t *testing.T) {
	var wg sync.WaitGroup
	frames := make([]int, 2)
	for g := range frames {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := gpu.NewRaster(120, 80)
			root := NewNode(&Class{Name: "roottest"})
			ctx := NewContext(root)
			root.X, root.Y, root.W, root.H = 0, 0, 120, 80
			defer ctx.Free()
			for i := 0; i < 40; i++ {
				n := NewCustom()
				CustomSet(n, &CustomClass{NaturalW: 20, NaturalH: 20,
					Frame: func(any, *Node) { frames[g]++ }}, nil)
				root.Add(n)
				n.X, n.Y, n.W, n.H = 0, 0, 20, 20
				ctx.Configure(120, 80)
				ctx.Render(r, 120, 80, true)
				n.Free()
			}
		}()
	}
	wg.Wait()
	require.Positive(t, frames[0])
	require.Positive(t, frames[1])
}

func TestOwnCustomsSkipsForeignAndFreedNodes(t *testing.T) {
	rootA := NewNode(&Class{Name: "a"})
	ctxA := NewContext(rootA)
	defer ctxA.Free()
	rootB := NewNode(&Class{Name: "b"})
	ctxB := NewContext(rootB)
	defer ctxB.Free()
	before := len(customsSnapshot())
	na, nb := NewCustom(), NewCustom()
	require.Equal(t, before+2, len(customsSnapshot()), "both nodes are registered")
	rootA.Add(na)
	rootB.Add(nb)

	require.Equal(t, []*customData{customOf(na)}, ctxA.ownCustoms())
	require.Equal(t, []*customData{customOf(nb)}, ctxB.ownCustoms())
	na.Free()
	require.Empty(t, ctxA.ownCustoms())
	nb.Free()
	require.Equal(t, before, len(customsSnapshot()), "freeing removes the registry entries")
	require.Empty(t, ctxB.ownCustoms())
}

func TestCustomFreeClearsRegistrySlot(t *testing.T) {
	a, b := NewCustom(), NewCustom()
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
