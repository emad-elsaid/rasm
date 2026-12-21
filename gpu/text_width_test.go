// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWidthCache_Measure(t *testing.T) {
	t.Run("BudgetPressure", func(t *testing.T) {
		cache := widthCache{budget: 512}

		for i := range 2000 {
			s := openSlot("", i%2, float32(12+i%3))
			key := runKey{s, strings.Repeat("W", i%32) + strconv.Itoa(i%11)}
			require.Equal(t, measureRun(s, key.text), cache.measure(key))
			require.LessOrEqual(t, cache.table.Load().used, cache.budget)
		}
	})

	t.Run("ConcurrentBudgetChanges", func(t *testing.T) {
		old := gRuns.budget + gWidths.budget

		t.Cleanup(func() { SetTextCacheBudgets(-1, old) })

		var wg sync.WaitGroup

		for i := range 4 {
			wg.Go(func() {
				size := float32(12 + i)

				for j := range 500 {
					text := "Amount " + strconv.Itoa(j%32)
					w, ok := MeasureText("", 0, size, text)
					run, drawn := PrepareText("", 0, size, text)

					if !ok || run == nil || w != drawn {
						t.Errorf("size %v: %q measured %v, drawn %v", size, text, w, drawn)

						return
					}
				}
			})
		}

		for range 100 {
			SetTextCacheBudgets(-1, 0)
			SetTextCacheBudgets(-1, 8192)
		}

		wg.Wait()
		SetTextCacheBudgets(-1, 0)
		MeasureText("", 0, 12, "uncached")
		require.Nil(t, gWidths.table.Load())
		require.Empty(t, gRuns.items)
	})
}
