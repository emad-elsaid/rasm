// SPDX-License-Identifier: GPL-3.0-or-later

package menu

import (
	"bytes"
	"cmp"
	"errors"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/emad-elsaid/rasm/core"
)

// shared: menus rank results using one search history and logical clock.
var (
	recentSearchesDisabled bool
	recentSearchesClock    int
	clearedSinceLoad       bool // guarded by recentSearches.Mu
	recentSearches         = &core.RecentCache{LogicalTimeByStr: map[string]int{}}
)

// RecentSearchesEnable turns recent search tracking on or off.
func RecentSearchesEnable(enabled bool) {
	recentSearches.Mu.Lock()
	defer recentSearches.Mu.Unlock()

	recentSearchesDisabled = !enabled
}

// RecentSearchesClear clears the shared cache in place.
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

// AddRecentSearch ranks the chosen item first for subsequent short queries.
func AddRecentSearch(chosen string) {
	recentSearches.Mu.Lock()
	defer recentSearches.Mu.Unlock()

	if recentSearchesDisabled {
		return
	}

	recentSearches.LogicalTimeByStr[chosen] = recentSearchesClock
	recentSearchesClock++
}

// RecentSearchesCache returns the shared cache or nil when tracking is disabled.
func RecentSearchesCache() *core.RecentCache {
	recentSearches.Mu.Lock()
	defer recentSearches.Mu.Unlock()

	if recentSearchesDisabled {
		return nil
	}

	return recentSearches
}

// RecentSearchesSave writes oldest first and removes the file only after an explicit clear.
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

// RecentSearchesLoad reads complete choices from the last MiB of the history file.
func RecentSearchesLoad(path string) error {
	return RecentSearchesLoadLimit(path, maxRecentBytes)
}

// RecentSearchesLoadLimit reads the newest complete lines within a byte budget; nonpositive uses 1 MiB.
func RecentSearchesLoadLimit(path string, budget int) error {
	if budget <= 0 {
		budget = maxRecentBytes
	}

	recentSearches.Mu.Lock()
	defer recentSearches.Mu.Unlock()

	if recentSearchesDisabled || path == "" {
		return nil
	}

	// A trailing newline adds no extra entry.
	recentSearchesClock = 0

	clearRecent()

	clearedSinceLoad = false

	data, err := readRecentTail(path, budget)

	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	for raw := range strings.Lines(string(data)) {
		line := strings.TrimSuffix(raw, "\n")

		recentSearches.LogicalTimeByStr[line] = recentSearchesClock
		recentSearchesClock++
	}

	return nil
}

func readRecentTail(path string, budget int) ([]byte, error) {
	fp, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	defer func() { _ = fp.Close() }()

	st, err := fp.Stat()
	if err != nil {
		return nil, err
	}

	cut := st.Size() > int64(budget)
	if cut { // one extra byte tells whether the tail starts on a line boundary
		if _, err := fp.Seek(st.Size()-int64(budget)-1, io.SeekStart); err != nil {
			return nil, err
		}
	}

	size := int64(budget)
	if cut {
		size++
	}

	data, err := io.ReadAll(io.LimitReader(fp, size))
	if err != nil {
		return nil, err
	}

	if !cut {
		return data, nil
	}

	if len(data) > budget {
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

const maxRecentBytes = 1 << 20
