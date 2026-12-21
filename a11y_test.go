// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestSetA11yHooks(t *testing.T) {
	t.Run("A11yHooksConcurrentPublication", func(t *testing.T) {
		old := a11yHooks.Swap(nil)

		t.Cleanup(func() { a11yHooks.Store(old) })

		var (
			calls      atomic.Int32
			incomplete atomic.Bool
		)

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

				ctx.A11y = func([]A11yNode, uint64) {}

				_, drawErr := ctx.Render(gpu.NewRaster(8, 8), 8, 8, true)
				require.NoError(t, drawErr)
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
	})

	t.Run("DefaultA11yHooksDoNotReplaceConfiguredHooks", func(t *testing.T) {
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
	})

	t.Run("CompetingA11yHookInstallers", func(t *testing.T) {
		old := a11yHooks.Swap(nil)

		t.Cleanup(func() { a11yHooks.Store(old) })

		var (
			called [2][4]atomic.Int32
			won    [2]bool
			wg     sync.WaitGroup
		)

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
				require.Equal(t, map[bool]int32{true: 1}[won[i]], called[i][j].Load())
			}
		}
	})
}
