// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCache(t *testing.T) {
	type first int

	type second int

	a, b := NewContext(nil), NewContext(nil)
	defer b.Free()

	value := Cache[first](a)

	*value = 42
	require.Same(t, value, Cache[first](a))
	require.Zero(t, *Cache[second](a))
	require.Zero(t, *Cache[first](b))

	*Cache[first](nil) = 1
	require.Zero(t, *Cache[first](nil))
	require.Zero(t, testing.AllocsPerRun(100, func() {
		Cache[first](a)
	}))

	a.OnFree(func() { require.Same(t, value, Cache[first](a)) })
	a.Free()
	require.Empty(t, a.local.entries)
}

func TestCaches_Close(t *testing.T) {
	var owner Caches

	a := NewContextWithResources(nil, nil, &owner)
	b := NewContextWithResources(nil, nil, &owner)
	cache := a.ImageCache()
	path := writeCachePNG(t, 4, 4)

	cache.SetBudget(0)
	require.Nil(t, cache.Get(path, imgFit()))
	require.Equal(t, 1, cache.Poll())

	img := cache.Get(path, imgFit())
	require.NotNil(t, img)
	imageNoteWaiter(a, path, Pixels(0, 0, 4, 4), img.Key)

	for _, ctx := range []*Context{a, b, a, b} {
		ctx.ImageCache().FrameBegin()
	}

	require.Same(t, img, b.ImageCache().Get(path, imgFit()))
	require.Equal(t, 1, cache.Stats().Decoded)

	a.Free()
	require.Empty(t, cache.source(path).waiters)
	require.Same(t, img, b.ImageCache().Get(path, imgFit()))
	b.Free()
	require.Equal(t, 1, cache.Stats().Entries)

	owner.Close()
	require.Zero(t, cache.Stats().Entries)
}
