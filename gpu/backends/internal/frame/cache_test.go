// Tests for the shared cache and helpers.
// SPDX-License-Identifier: GPL-3.0-or-later
package frame

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCache_Put(t *testing.T) {
	t.Run("CacheEvictsOldest", func(t *testing.T) {
		c := NewCache[int, string](2)
		_, ok := c.Put(1, "a")
		require.False(t, ok)
		c.Put(2, "b")

		ev, ok := c.Put(3, "c")
		require.True(t, ok)
		require.Equal(t, "a", ev)

		_, hit := c.Get(1)
		require.False(t, hit)
		require.Equal(t, 2, c.Len())
	})

	t.Run("CachePutEvictionClearsTheVacatedSlot", func(t *testing.T) {
		c := NewCache[string, int](2)

		c.order = make([]string, 0, 8) // room to append in place, keeping one backing array
		c.Put("a", 1)
		c.Put("b", 2)

		back := c.order[:cap(c.order)]
		require.Equal(t, "a", back[0])
		c.Put("c", 3)
		require.Equal(t, "", back[0], "the evicted key must not stay reachable through the backing array")
		require.Equal(t, []string{"b", "c"}, c.order)
	})
}

func TestCache_Delete(t *testing.T) {
	t.Run("CacheSkipsDeletedKeys", func(t *testing.T) {
		c := NewCache[int, string](2)
		c.Put(1, "a")
		c.Put(2, "b")
		c.Delete(1)

		_, ok := c.Put(3, "c")
		require.False(t, ok)

		ev, ok := c.Put(4, "d")
		require.True(t, ok)
		require.Equal(t, "b", ev)
	})

	t.Run("CacheReputAfterDelete", func(t *testing.T) {
		c := NewCache[int, int](2)
		c.Put(1, 1)
		c.Delete(1)

		c.Put(1, 1)
		c.Put(2, 2)
		require.Equal(t, 2, c.Len())

		_, ok := c.Put(3, 3)
		require.True(t, ok)

		_, live := c.Get(2)
		require.True(t, live)
	})

	t.Run("CacheEvictionAndDeleteDropKeys", func(t *testing.T) {
		c := NewCache[string, int](2)
		c.Put("a", 1)
		c.Put("b", 2)

		ev, ok := c.Put("c", 3)
		require.True(t, ok)
		require.Equal(t, 1, ev)
		require.Equal(t, 2, c.Len())

		c.Delete("b")
		require.Equal(t, 1, c.Len())

		_, ok = c.Get("b")
		require.False(t, ok)

		c.Put("d", 4)
		c.Put("e", 5)
		require.Equal(t, 2, c.Len())
		// the order slice never keeps keys that left the cache
		require.Len(t, c.order, 2)

		for _, k := range c.order[:cap(c.order)][len(c.order):] {
			require.Empty(t, k, "vacated order slots are cleared")
		}
	})
}
