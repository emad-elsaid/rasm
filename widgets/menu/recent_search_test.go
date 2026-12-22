// SPDX-License-Identifier: GPL-3.0-or-later

package menu

import (
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm/core"
	"github.com/stretchr/testify/require"
)

func TestRecentSearches_Add(t *testing.T) {
	var h RecentSearches

	h.Add("Add Cube")

	s := core.NewStringSearch[int](h.Cache(), core.HeuristicFirstGroup)
	s.Add("Add Cube", 0, 0)
	s.Add("Add Cylinder", 1, 0)
	// a short query prefers recently used items
	require.Equal(t, 0, s.Query("a")[0])

	// Build the search after recording choices so results include their timestamps.
	h.Add("Add Cylinder")

	s = core.NewStringSearch[int](h.Cache(), core.HeuristicFirstGroup)
	s.Add("Add Cube", 0, 0)
	s.Add("Add Cylinder", 1, 0)

	results := s.Query("")
	require.Equal(t, 1, results[0])
	require.Equal(t, 0, results[1])
}

func TestRecentSearches_Save(t *testing.T) {
	t.Run("RecentSearchesSaveLoad", func(t *testing.T) {
		var h RecentSearches

		h.Add("first")
		h.Add("second")

		const name = "recent-searches.txt"

		dir := t.TempDir()
		path := filepath.Join(dir, name)
		require.NoError(t, h.Save(path))

		data, err := fs.ReadFile(os.DirFS(dir), name)
		require.NoError(t, err)
		require.Equal(t, "first\nsecond\n", string(data)) // oldest first

		h.Clear()
		require.NoError(t, h.Load(path))
		require.Equal(t, 0, h.Cache().LogicalTimeByStr["first"])
		require.Equal(t, 1, h.Cache().LogicalTimeByStr["second"])

		// The trailing newline adds no entry, so the next add gets time 2.
		_, ok := h.Cache().LogicalTimeByStr[""]
		require.False(t, ok)
		h.Add("third")
		require.Equal(t, 2, h.Cache().LogicalTimeByStr["third"])

		// save -> load -> save is byte-identical
		require.NoError(t, h.Save(path))

		data2, err := fs.ReadFile(os.DirFS(dir), name)
		require.NoError(t, err)
		require.Equal(t, "first\nsecond\nthird\n", string(data2))
	})

	t.Run("RecentSearchesSaveAfterFailedLoadKeepsFile", func(t *testing.T) {
		var h RecentSearches

		dir := filepath.Join(t.TempDir(), "recent")
		require.NoError(t, os.Mkdir(dir, 0o750))
		require.Error(t, h.Load(dir))
		require.NoError(t, h.Save(dir))
		require.DirExists(t, dir)
	})

	t.Run("RecentSearchesSaveWithoutClearKeepsFile", func(t *testing.T) {
		var h RecentSearches

		path := filepath.Join(t.TempDir(), "recent")
		require.NoError(t, os.WriteFile(path, []byte("keep\n"), 0o600))
		require.NoError(t, h.Load(filepath.Join(t.TempDir(), "missing")))
		require.NoError(t, h.Save(path))
		require.FileExists(t, path)
	})
}

func TestRecentSearches_Clear(t *testing.T) {
	t.Run("RecentSearchesClearInPlace", func(t *testing.T) {
		var h RecentSearches

		c := h.Cache()

		h.Add("x")
		require.Contains(t, c.LogicalTimeByStr, "x")
		h.Clear()
		require.Empty(t, c.LogicalTimeByStr, "a held pointer sees the clear")
		require.Same(t, c, h.Cache())
	})

	t.Run("QueryRecentOrdering", func(t *testing.T) {
		var h RecentSearches

		h.Add("cube c")
		h.Add("cube b")

		s := core.NewStringSearch[int](h.Cache(), core.HeuristicFirstGroup)
		for i, str := range []string{"cube a", "cube b", "cube c", "cube d"} {
			s.Add(str, i, 0)
		}

		require.Equal(t, []int{1, 2, 0, 3}, s.Query("c"))
	})

	t.Run("RecentSearchesClearPersists", func(t *testing.T) {
		var h RecentSearches

		path := filepath.Join(t.TempDir(), "recent")

		h.Add("a")
		require.NoError(t, h.Save(path))
		require.FileExists(t, path)

		h.Clear()
		require.NoError(t, h.Save(path))
		require.NoFileExists(t, path)
		require.NoError(t, h.Save(path)) // already gone
		require.NoError(t, h.Load(path))
		require.Empty(t, h.Cache().LogicalTimeByStr)
	})
}

func TestRecentSearches_Load(t *testing.T) {
	t.Run("RecentSearchesLoadLimits", func(t *testing.T) {
		var h RecentSearches

		require.NoError(t, h.Load(t.TempDir()+"/missing"))

		path := filepath.Join(t.TempDir(), "recent")
		require.NoError(t, os.WriteFile(path, []byte(numberedLines(10050)), 0o600))
		require.NoError(t, h.Load(path))
		require.Len(t, h.Cache().LogicalTimeByStr, 10050)
		require.NoError(t, os.WriteFile(path, []byte("first\nlast\n"), 0o600))
		require.NoError(t, h.LoadLimit(path, 5))
		require.Len(t, h.Cache().LogicalTimeByStr, 1)
		require.Contains(t, h.Cache().LogicalTimeByStr, "last")
	})

	t.Run("RecentSearchesLoadOversized", func(t *testing.T) {
		var h RecentSearches

		load := func(t *testing.T, content string) map[string]int {
			t.Helper()

			path := filepath.Join(t.TempDir(), "recent")
			require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
			require.NoError(t, h.Load(path))

			return h.Cache().LogicalTimeByStr
		}
		t.Run("partial first line is dropped", func(t *testing.T) {
			got := load(t, strings.Repeat("x", maxRecentBytes)+"\nkeep1\nkeep2\n")
			require.Equal(t, map[string]int{"keep1": 0, "keep2": 1}, got)
		})
		t.Run("multibyte cut", func(t *testing.T) {
			got := load(t, strings.Repeat("é", maxRecentBytes/2)+"é\nkeep\n")
			require.Equal(t, map[string]int{"keep": 0}, got)
		})
		t.Run("boundary on a line start", func(t *testing.T) {
			tail := "keep\n"

			got := load(t, "gone\n"+strings.Repeat("y", maxRecentBytes-len(tail)-1)+"\n"+tail)
			for k := range got {
				require.NotContains(t, k, "gone")
			}

			require.Contains(t, got, "keep")
		})
		t.Run("single oversized line", func(t *testing.T) {
			require.Empty(t, load(t, strings.Repeat("z", 2*maxRecentBytes)))
		})
		t.Run("single oversized line then newline", func(t *testing.T) {
			require.Empty(t, load(t, strings.Repeat("z", 2*maxRecentBytes)+"\n"))
		})
	})
}

func numberedLines(n int) string {
	var b strings.Builder

	for i := range n {
		b.WriteString(strconv.Itoa(i) + "\n")
	}

	return b.String()
}
