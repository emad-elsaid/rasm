// SPDX-License-Identifier: GPL-3.0-or-later

package menu

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm/core"
	"github.com/stretchr/testify/require"
)

func TestAddRecentSearch(t *testing.T) {
	RecentSearchesEnable(true)
	defer RecentSearchesEnable(true)

	RecentSearchesClear()

	defer RecentSearchesClear()

	AddRecentSearch("Add Cube")

	s := core.NewStringSearch[int](RecentSearchesCache(), core.HeuristicFirstGroup)
	s.Add("Add Cube", 0, 0)
	s.Add("Add Cylinder", 1, 0)
	// a short query prefers recently used items
	require.Equal(t, 0, s.Query("a")[0])

	// Build the search after recording choices so results include their timestamps.
	AddRecentSearch("Add Cylinder")

	s = core.NewStringSearch[int](RecentSearchesCache(), core.HeuristicFirstGroup)
	s.Add("Add Cube", 0, 0)
	s.Add("Add Cylinder", 1, 0)

	results := s.Query("")
	require.Equal(t, 1, results[0])
	require.Equal(t, 0, results[1])
}

func TestRecentSearchesSave(t *testing.T) {
	t.Run("RecentSearchesSaveLoad", func(t *testing.T) {
		RecentSearchesEnable(true)
		defer RecentSearchesEnable(true)

		RecentSearchesClear()

		defer RecentSearchesClear()

		AddRecentSearch("first")
		AddRecentSearch("second")

		path := filepath.Join(t.TempDir(), "recent-searches.txt")
		require.NoError(t, RecentSearchesSave(path))

		data, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, "first\nsecond\n", string(data)) // oldest first

		RecentSearchesClear()
		require.NoError(t, RecentSearchesLoad(path))
		require.Equal(t, 0, RecentSearchesCache().LogicalTimeByStr["first"])
		require.Equal(t, 1, RecentSearchesCache().LogicalTimeByStr["second"])

		// The trailing newline adds no entry, so the next add gets time 2.
		_, ok := RecentSearchesCache().LogicalTimeByStr[""]
		require.False(t, ok)
		AddRecentSearch("third")
		require.Equal(t, 2, RecentSearchesCache().LogicalTimeByStr["third"])

		// save -> load -> save is byte-identical
		require.NoError(t, RecentSearchesSave(path))

		data2, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, "first\nsecond\nthird\n", string(data2))
	})

	t.Run("RecentSearchesSaveAfterFailedLoadKeepsFile", func(t *testing.T) {
		RecentSearchesEnable(true)
		RecentSearchesClear()
		t.Cleanup(RecentSearchesClear)

		dir := filepath.Join(t.TempDir(), "recent")
		require.NoError(t, os.Mkdir(dir, 0o755))
		require.Error(t, RecentSearchesLoad(dir))
		require.NoError(t, RecentSearchesSave(dir))
		require.DirExists(t, dir)
	})

	t.Run("RecentSearchesSaveWithoutClearKeepsFile", func(t *testing.T) {
		RecentSearchesEnable(true)
		RecentSearchesClear()
		t.Cleanup(RecentSearchesClear)

		path := filepath.Join(t.TempDir(), "recent")
		require.NoError(t, os.WriteFile(path, []byte("keep\n"), 0o600))
		require.NoError(t, RecentSearchesLoad(filepath.Join(t.TempDir(), "missing")))
		require.NoError(t, RecentSearchesSave(path))
		require.FileExists(t, path)
	})
}

func TestRecentSearchesClear(t *testing.T) {
	t.Run("RecentSearchesClearInPlace", func(t *testing.T) {
		RecentSearchesClear()

		c := RecentSearchesCache()

		AddRecentSearch("x")
		require.Contains(t, c.LogicalTimeByStr, "x")
		RecentSearchesClear()
		require.Empty(t, c.LogicalTimeByStr, "a held pointer sees the clear")
		require.Same(t, c, RecentSearchesCache())
	})

	t.Run("QueryRecentOrdering", func(t *testing.T) {
		RecentSearchesClear()
		t.Cleanup(RecentSearchesClear)
		AddRecentSearch("cube c")
		AddRecentSearch("cube b")

		s := core.NewStringSearch[int](RecentSearchesCache(), core.HeuristicFirstGroup)
		for i, str := range []string{"cube a", "cube b", "cube c", "cube d"} {
			s.Add(str, i, 0)
		}

		require.Equal(t, []int{1, 2, 0, 3}, s.Query("c"))
	})

	t.Run("RecentSearchesClearPersists", func(t *testing.T) {
		RecentSearchesEnable(true)
		RecentSearchesClear()
		t.Cleanup(RecentSearchesClear)

		path := filepath.Join(t.TempDir(), "recent")

		AddRecentSearch("a")
		require.NoError(t, RecentSearchesSave(path))
		require.FileExists(t, path)

		RecentSearchesClear()
		require.NoError(t, RecentSearchesSave(path))
		require.NoFileExists(t, path)
		require.NoError(t, RecentSearchesSave(path)) // already gone
		require.NoError(t, RecentSearchesLoad(path))
		require.Empty(t, RecentSearchesCache().LogicalTimeByStr)
	})
}

func TestRecentSearchesLoad(t *testing.T) {
	t.Run("RecentSearchesLoadLimits", func(t *testing.T) {
		RecentSearchesClear()
		t.Cleanup(RecentSearchesClear)
		require.NoError(t, RecentSearchesLoad(t.TempDir()+"/missing"))

		path := filepath.Join(t.TempDir(), "recent")
		require.NoError(t, os.WriteFile(path, []byte(numberedLines(10050)), 0o600))
		require.NoError(t, RecentSearchesLoad(path))
		require.Len(t, RecentSearchesCache().LogicalTimeByStr, 10050)
		require.NoError(t, os.WriteFile(path, []byte("first\nlast\n"), 0o600))
		require.NoError(t, RecentSearchesLoadLimit(path, 5))
		require.Len(t, RecentSearchesCache().LogicalTimeByStr, 1)
		require.Contains(t, RecentSearchesCache().LogicalTimeByStr, "last")
	})

	t.Run("RecentSearchesLoadOversized", func(t *testing.T) {
		RecentSearchesClear()
		t.Cleanup(RecentSearchesClear)

		load := func(t *testing.T, content string) map[string]int {
			path := filepath.Join(t.TempDir(), "recent")
			require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
			require.NoError(t, RecentSearchesLoad(path))

			return RecentSearchesCache().LogicalTimeByStr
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
