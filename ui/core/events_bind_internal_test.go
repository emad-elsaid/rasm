// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func bindingCount() int {
	bindingsMu.Lock()
	defer bindingsMu.Unlock()
	return len(bindings)
}

func TestUnbindLeavesNoMapEntry(t *testing.T) {
	before := bindingCount()
	ctx := kit.NewContext(kit.NewColumn())
	Bind(ctx)
	require.Equal(t, before+1, bindingCount())
	Unbind(ctx)
	require.Equal(t, before, bindingCount())
}

func TestDroppedContextReleasesItsBinding(t *testing.T) {
	before := bindingCount()
	func() {
		ctx := kit.NewContext(kit.NewColumn())
		Bind(ctx)
		ctx.Free() // the kit's own registry would otherwise keep it alive
	}()
	require.Eventually(t, func() bool {
		runtime.GC()
		return bindingCount() == before
	}, 5*time.Second, 10*time.Millisecond)
}

func TestUnbindKeepsCallerReplacedOn(t *testing.T) {
	ctx := kit.NewContext(kit.NewColumn())
	Bind(ctx)
	called := false
	ctx.On = func(kit.Event) { called = true }
	Unbind(ctx)
	ctx.On(kit.CallEvent{})
	require.True(t, called)
}

func TestDispatchRacesUnbindSafely(t *testing.T) {
	for i := 0; i < 50; i++ {
		ctx := kit.NewContext(kit.NewColumn())
		Bind(ctx)
		on := ctx.On
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				on(kit.CallEvent{Fn: func() {}})
			}
		}()
		go func() {
			defer wg.Done()
			Unbind(ctx)
		}()
		wg.Wait()
	}
}
