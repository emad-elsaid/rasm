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

// RecentSearches ranks choices across menus that share it. Its zero value is ready to use.
type RecentSearches struct {
	cache            core.RecentCache
	clock            int
	disabled         bool
	clearedSinceLoad bool
}

// Enable turns recent search tracking on or off.
func (h *RecentSearches) Enable(enabled bool) {
	h.cache.Mu.Lock()
	defer h.cache.Mu.Unlock()

	h.disabled = !enabled
}

// Clear clears the shared cache in place.
func (h *RecentSearches) Clear() {
	h.cache.Mu.Lock()
	defer h.cache.Mu.Unlock()

	clear(h.cache.LogicalTimeByStr)

	h.clock = 0
	h.clearedSinceLoad = true
}

// Add ranks the chosen item first for subsequent short queries.
func (h *RecentSearches) Add(chosen string) {
	h.cache.Mu.Lock()
	defer h.cache.Mu.Unlock()

	if h.disabled {
		return
	}

	h.record(chosen)
}

// Cache returns the shared cache or nil when tracking is disabled.
func (h *RecentSearches) Cache() *core.RecentCache {
	h.cache.Mu.Lock()
	defer h.cache.Mu.Unlock()

	if h.disabled {
		return nil
	}

	return &h.cache
}

// Save writes oldest first and removes the file only after an explicit clear.
func (h *RecentSearches) Save(path string) error {
	h.cache.Mu.Lock()
	defer h.cache.Mu.Unlock()

	if h.disabled || path == "" {
		return nil
	}

	if len(h.cache.LogicalTimeByStr) == 0 {
		if !h.clearedSinceLoad {
			return nil
		}

		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}

		h.clearedSinceLoad = false

		return nil
	}

	type entry struct {
		time int
		str  string
	}

	values := make([]entry, 0, len(h.cache.LogicalTimeByStr))
	for str, t := range h.cache.LogicalTimeByStr {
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

	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		return err
	}

	h.clearedSinceLoad = false

	return nil
}

// Load reads complete choices from the last MiB of the history file.
func (h *RecentSearches) Load(path string) error {
	return h.LoadLimit(path, maxRecentBytes)
}

// LoadLimit reads the newest complete lines within a byte budget; nonpositive uses 1 MiB.
func (h *RecentSearches) LoadLimit(path string, budget int) error {
	if budget <= 0 {
		budget = maxRecentBytes
	}

	h.cache.Mu.Lock()
	defer h.cache.Mu.Unlock()

	if h.disabled || path == "" {
		return nil
	}

	clear(h.cache.LogicalTimeByStr)

	h.clock = 0
	h.clearedSinceLoad = false

	data, err := readRecentTail(path, budget)

	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	for raw := range strings.Lines(string(data)) {
		h.record(strings.TrimSuffix(raw, "\n"))
	}

	return nil
}

func (h *RecentSearches) record(chosen string) {
	if h.cache.LogicalTimeByStr == nil {
		h.cache.LogicalTimeByStr = make(map[string]int)
	}

	h.cache.LogicalTimeByStr[chosen] = h.clock
	h.clock++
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
