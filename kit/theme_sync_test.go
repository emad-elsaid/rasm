// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUpdateSettingsKeepsNestedUpdate(t *testing.T) {
	saveThemeState(t)
	SetScale(1)
	SetFontSize(11)
	first := true
	updateSettings(func(s *runtimeSettings) {
		if first {
			first = false
			SetScale(2) // a concurrent writer lands mid-update
		}
		s.fontPoints = 20
	})
	require.Equal(t, float32(2), settingsNow().scale)
	require.Equal(t, float32(20), settingsNow().fontPoints)
}

func TestUpdateActiveThemeKeepsNestedUpdate(t *testing.T) {
	saveThemeState(t)
	require.NoError(t, SetTheme("dark"))
	first := true
	updateActiveTheme(func(th *Theme) {
		if first {
			first = false
			require.True(t, ThemeSetNum("button.roundness", 0.25))
		}
		themeKeySetNum(th, findThemeKey("slider.roundness"), 0.75)
	})
	b, _ := ThemeNum("button.roundness")
	s, _ := ThemeNum("slider.roundness")
	require.InDelta(t, 0.25, b, 1e-6)
	require.InDelta(t, 0.75, s, 1e-6)
}

// Race test: run with -race.
func TestThemeRegistryConcurrent(t *testing.T) {
	saveThemeState(t)
	contextsMu.Lock() // contexts leaked by other tests have unsynchronized hosts
	saved := contexts
	contexts = nil
	contextsMu.Unlock()
	t.Cleanup(func() {
		contextsMu.Lock()
		contexts = saved
		contextsMu.Unlock()
	})

	var wg sync.WaitGroup
	for w := range 4 {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()

			for range 50 {
				name := fmt.Sprintf("Race%d", w)
				_ = ThemeLoadJSON(
					[]byte(
						`{"themes":[{"name":"` + name + `","colors":{"button.background":"#102030","bogus.key":1}}]}`,
					),
				)
				_ = SetTheme(name)
				_ = SetTheme("dark")
				ThemeCount()
				ThemeAt(0)
				ThemeNameAt(0)
				ThemeIgnored()
				ThemeAdded()
				ThemeColor("button.background")
				ThemeNum("button.roundness")
				ThemeSetNum("slider.roundness", 0.5)
			}
		}(w)
	}
	wg.Wait()
}
