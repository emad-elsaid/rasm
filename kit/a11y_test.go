// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func TestSetA11yHooks(t *testing.T) {
	t.Run("A11yHooksConcurrentPublication", testA11yHooksConcurrentPublication)
	t.Run("DefaultA11yHooksDoNotReplaceConfiguredHooks", testDefaultA11yHooksDoNotReplaceConfiguredHooks)
	t.Run("CompetingA11yHookInstallers", testCompetingA11yHookInstallers)
}

func testA11yHooksConcurrentPublication(t *testing.T) {
	old := a11yHooks.Swap(nil)
	t.Cleanup(func() { a11yHooks.Store(old) })
	var calls atomic.Int32
	var incomplete atomic.Bool
	hooks := A11yHooks{
		NodeFree: func(*Base) { calls.Add(1) },
		CtxFree:  func(*Context) { calls.Add(1) },
		Forget:   func(*Context, *Base) { calls.Add(1) },
		Publish:  func(*Context, string) { calls.Add(1) },
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start

		for range 1000 {
			SetA11yHooks(hooks)
		}
	}()
	go func() {
		defer wg.Done()
		<-start

		for range 1000 {
			snapshot := a11yHooks.Load()
			if snapshot != nil {
				if snapshot.NodeFree == nil || snapshot.CtxFree == nil || snapshot.Forget == nil ||
					snapshot.Publish == nil {
					incomplete.Store(true)
				}
			}

			ctx := NewContext(newTestStack())
			ctx.A11y = A11yBridgeFunc(func([]A11yNode, uint64) {})
			ctx.Render(gpu.NewRaster(8, 8), 8, 8, true)
			ctx.Free()
		}
	}()
	close(start)
	wg.Wait()
	require.False(t, incomplete.Load())
	got := a11yHooks.Load()
	require.NotNil(t, got)
	require.NotNil(t, got.NodeFree)
	require.NotNil(t, got.CtxFree)
	require.NotNil(t, got.Forget)
	require.NotNil(t, got.Publish)
	before := calls.Load()
	ctx := NewContext(newTestStack())
	ctx.Free()
	require.Greater(t, calls.Load(), before)
}

func testDefaultA11yHooksDoNotReplaceConfiguredHooks(t *testing.T) {
	old := a11yHooks.Swap(nil)
	t.Cleanup(func() { a11yHooks.Store(old) })
	require.False(t, SetA11yHooks(A11yHooks{}))

	first := A11yHooks{
		NodeFree: func(*Base) {},
		CtxFree:  func(*Context) {},
		Forget:   func(*Context, *Base) {},
		Publish:  func(*Context, string) {},
	}
	for _, incomplete := range []A11yHooks{
		{CtxFree: first.CtxFree, Forget: first.Forget, Publish: first.Publish},
		{NodeFree: first.NodeFree, Forget: first.Forget, Publish: first.Publish},
		{NodeFree: first.NodeFree, CtxFree: first.CtxFree, Publish: first.Publish},
		{NodeFree: first.NodeFree, CtxFree: first.CtxFree, Forget: first.Forget},
	} {
		require.False(t, SetA11yHooks(incomplete))
	}
	require.True(t, SetA11yHooks(first))
	configured := a11yHooks.Load()
	require.False(t, SetA11yHooks(first))
	require.Same(t, configured, a11yHooks.Load())
}

func testCompetingA11yHookInstallers(t *testing.T) {
	old := a11yHooks.Swap(nil)
	t.Cleanup(func() { a11yHooks.Store(old) })
	var called [2][4]atomic.Int32
	var won [2]bool
	var wg sync.WaitGroup
	start := make(chan struct{})

	for i := range won {
		wg.Go(func() {
			<-start
			won[i] = SetA11yHooks(A11yHooks{
				NodeFree: func(*Base) { called[i][0].Add(1) },
				CtxFree:  func(*Context) { called[i][1].Add(1) },
				Forget:   func(*Context, *Base) { called[i][2].Add(1) },
				Publish:  func(*Context, string) { called[i][3].Add(1) },
			})
		})
	}
	close(start)
	wg.Wait()
	require.NotEqual(t, won[0], won[1])
	hooks := a11yHooks.Load()
	require.NotNil(t, hooks)
	hooks.NodeFree(nil)
	hooks.CtxFree(nil)
	hooks.Forget(nil, nil)
	hooks.Publish(nil, "")

	for i := range won {
		for j := range called[i] {
			if won[i] {
				require.EqualValues(t, 1, called[i][j].Load())
			} else {
				require.Zero(t, called[i][j].Load())
			}
		}
	}
}
