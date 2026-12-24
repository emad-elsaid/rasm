// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWidthCache_Measure(t *testing.T) {
	fonts := NewResources()

	t.Run("SharedSuffix", func(t *testing.T) {
		s := fonts.openSlot("", 0, 14)
		narrow := runKey{s, "iii total"}
		wide := runKey{s, "WWW total"}
		cache := widthCache{budget: 8192}

		for range 3 {
			require.InDelta(t, measureRun(s, narrow.text), cache.measure(s, narrow.text), 0)
			require.InDelta(t, measureRun(s, wide.text), cache.measure(s, wide.text), 0)
		}

		table := cache.table.Load()
		require.NotNil(t, table)
		require.True(t, table.slots[table.primary(narrow)].Load().matches(narrow))
		require.True(t, table.slots[table.secondary(wide)].Load().matches(wide))
	})

	t.Run("BudgetPressure", func(t *testing.T) {
		cache := widthCache{budget: 512}

		for i := range 2000 {
			s := fonts.openSlot("", i%2, float32(12+i%3))
			key := runKey{s, strings.Repeat("W", i%32) + strconv.Itoa(i%11)}
			require.InDelta(t, measureRun(s, key.text), cache.measure(s, key.text), 0)
			require.LessOrEqual(t, cache.table.Load().used, cache.budget)
		}
	})

	t.Run("ConcurrentBudgetChanges", func(t *testing.T) {
		tr := NewResources()

		var wg sync.WaitGroup

		for i := range 4 {
			wg.Go(func() {
				size := float32(12 + i)

				for j := range 500 {
					text := "Amount " + strconv.Itoa(j%32)
					w, ok := tr.MeasureText("", 0, size, text)
					run, drawn := tr.PrepareText("", 0, size, text)

					if !ok || run == nil || w != drawn {
						t.Errorf("size %v: %q measured %v, drawn %v", size, text, w, drawn)

						return
					}
				}
			})
		}

		for range 100 {
			tr.SetTextCacheBudgets(-1, 0)
			tr.SetTextCacheBudgets(-1, 8192)
		}

		wg.Wait()
		tr.SetTextCacheBudgets(-1, 0)
		tr.MeasureText("", 0, 12, "uncached")
		require.Nil(t, tr.widths.table.Load())
		require.Empty(t, tr.runs.items)
	})
}
