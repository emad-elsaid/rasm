// The recent-searches cache (interface_string_search.cc) and its persistence.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package menus

import (
	"cmp"
	"errors"
	"os"
	"slices"
	"strings"

	"github.com/emad-elsaid/bui-go/core"
)

var (
	recentSearchesDisabled bool
	recentSearchesClock    int
	recentSearches         = &core.RecentCache{LogicalTimeByStr: map[string]int{}}
)

// RecentSearchesEnable is BK_recent_searches_enable.
func RecentSearchesEnable(enabled bool) {
	recentSearches.Mu.Lock()
	defer recentSearches.Mu.Unlock()
	recentSearchesDisabled = !enabled
}

// RecentSearchesClear is BK_recent_searches_clear: the cache object is a
// singleton, cleared in place (a held pointer sees the clear).
func RecentSearchesClear() {
	recentSearches.Mu.Lock()
	defer recentSearches.Mu.Unlock()
	clearRecent()
}

func clearRecent() {
	recentSearchesClock = 0
	if recentSearches == nil {
		recentSearches = &core.RecentCache{LogicalTimeByStr: map[string]int{}}
		return
	}
	for k := range recentSearches.LogicalTimeByStr {
		delete(recentSearches.LogicalTimeByStr, k)
	}
}

// AddRecentSearch is bk_search_recent_add: the chosen item ranks first
// for short queries afterwards.
func AddRecentSearch(chosen string) {
	recentSearches.Mu.Lock()
	defer recentSearches.Mu.Unlock()
	if recentSearchesDisabled {
		return
	}
	recentSearches.LogicalTimeByStr[chosen] = recentSearchesClock
	recentSearchesClock++
}

// RecentSearchesCache is bk_search_recent_cache: nil when disabled.
func RecentSearchesCache() *core.RecentCache {
	recentSearches.Mu.Lock()
	defer recentSearches.Mu.Unlock()
	if recentSearchesDisabled {
		return nil
	}
	return recentSearches
}

// RecentSearchesSave is BK_recent_searches_save: one item per line,
// oldest first; no file when the cache is empty.
func RecentSearchesSave(path string) error {
	recentSearches.Mu.Lock()
	defer recentSearches.Mu.Unlock()
	if recentSearchesDisabled || path == "" || len(recentSearches.LogicalTimeByStr) == 0 {
		return nil
	}
	type entry struct {
		time int
		str  string
	}
	values := make([]entry, 0, len(recentSearches.LogicalTimeByStr))
	for str, t := range recentSearches.LogicalTimeByStr {
		values = append(values, entry{t, str})
	}
	slices.SortFunc(values, func(a, b entry) int {
		return cmp.Or(cmp.Compare(a.time, b.time), strings.Compare(a.str, b.str))
	})
	var b strings.Builder
	for _, e := range values {
		b.WriteString(e.str)
		b.WriteByte('\n')
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// RecentSearchesLoad is BK_recent_searches_load.
func RecentSearchesLoad(path string) error {
	recentSearches.Mu.Lock()
	defer recentSearches.Mu.Unlock()
	if recentSearchesDisabled || path == "" {
		return nil
	}
	// a load resets the clock and reads one entry per line, as
	// std::getline: no phantom entry for the trailing newline
	recentSearchesClock = 0
	clearRecent()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(data) > maxRecentBytes {
		data = data[len(data)-maxRecentBytes:]
	}
	lines := strings.Split(string(data), "\n")
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	if len(lines) > maxRecentLines {
		lines = lines[len(lines)-maxRecentLines:]
	}
	for _, line := range lines {
		recentSearches.LogicalTimeByStr[line] = recentSearchesClock
		recentSearchesClock++
	}
	return nil
}

const (
	maxRecentBytes = 1 << 20
	maxRecentLines = 10000
)
