// The recent-searches cache (interface_string_search.cc) and its persistence.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package menus

import (
	"bytes"
	"cmp"
	"errors"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/emad-elsaid/bui-go/core"
)

var (
	recentSearchesDisabled bool
	recentSearchesClock    int
	clearedSinceLoad       bool // guarded by recentSearches.Mu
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
	clearedSinceLoad = true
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
// oldest first; an empty cache removes the file only after an explicit clear.
func RecentSearchesSave(path string) error {
	recentSearches.Mu.Lock()
	defer recentSearches.Mu.Unlock()
	if recentSearchesDisabled || path == "" {
		return nil
	}
	if len(recentSearches.LogicalTimeByStr) == 0 {
		if !clearedSinceLoad {
			return nil
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		clearedSinceLoad = false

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
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return err
	}
	clearedSinceLoad = false

	return nil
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
	clearedSinceLoad = false
	data, err := readRecentTail(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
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

// readRecentTail reads at most the last maxRecentBytes, whole lines only: a
// cut-off first line is dropped, and a single oversized line yields nothing.
func readRecentTail(path string) ([]byte, error) {
	fp, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = fp.Close() }()
	st, err := fp.Stat()
	if err != nil {
		return nil, err
	}
	cut := st.Size() > maxRecentBytes
	if cut { // one extra byte tells whether the tail starts on a line boundary
		if _, err := fp.Seek(st.Size()-maxRecentBytes-1, io.SeekStart); err != nil {
			return nil, err
		}
	}
	data, err := io.ReadAll(io.LimitReader(fp, maxRecentBytes+1))
	if err != nil {
		return nil, err
	}
	if !cut {
		return data, nil
	}
	if len(data) > maxRecentBytes {
		if data[0] == '\n' {
			return data[1:], nil
		}
		data = data[1:]
	}
	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		return data[i+1:], nil
	}

	return nil, nil
}

const (
	maxRecentBytes = 1 << 20
	maxRecentLines = 10000
)
