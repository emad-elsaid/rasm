// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestChargeText(t *testing.T) {
	fonts := NewTextResources()

	cache := newTextCache[string, *int](fonts, 1024)
	old := cache.put("label", new(int), 1)
	chargeText(cache, "label", old, 1024)

	_, ok := cache.get("label")
	require.False(t, ok)

	current := cache.put("label", new(int), 1)
	chargeText(cache, "label", old, 1024)

	got, ok := cache.get("label")
	require.True(t, ok)
	require.Same(t, current, got)
}
