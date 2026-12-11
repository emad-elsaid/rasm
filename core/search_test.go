// Tests for the search, undo and precision ports.
// SPDX-License-Identifier: GPL-3.0-or-later
package core

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExtractNormalizedWords(t *testing.T) {
	words, groups := ExtractNormalizedWords("Add Cube")
	require.Equal(t, []string{"add", "cube"}, words)
	require.Equal(t, []int{0, 0}, groups)

	// the menu arrow is a separator and starts a new group
	words, groups = ExtractNormalizedWords("Mesh ▸ Add Cube")
	require.Equal(t, []string{"mesh", "add", "cube"}, words)
	require.Equal(t, []int{0, 1, 1}, groups)

	words, groups = ExtractNormalizedWords("a-b_c/d")
	require.Equal(t, []string{"a", "b", "c", "d"}, words)
	require.Equal(t, []int{0, 0, 0, 0}, groups)
}

func TestDamerauLevenshtein(t *testing.T) {
	require.Equal(t, 0, DamerauLevenshtein("something", "something"))
	require.Equal(t, 1, DamerauLevenshtein("ca", "ac")) // transposition
	require.Equal(t, 1, DamerauLevenshtein("hello", "hell"))
	require.Equal(t, 1, DamerauLevenshtein("ab", "b")) // one deletion
	require.Equal(t, 3, DamerauLevenshtein("", "abc"))
	require.Equal(t, 1, DamerauLevenshtein("é", "e"))
}

func TestFuzzyMatchErrors(t *testing.T) {
	require.Equal(t, 0, GetFuzzyMatchErrors("cube", "add cube")) // substring
	require.Equal(t, 1, GetFuzzyMatchErrors("cude", "cube"))     // one substitution
	require.Equal(t, -1, GetFuzzyMatchErrors("xyz", "add cube"))
	require.Equal(t, -1, GetFuzzyMatchErrors("x", "add cube")) // single char, absent
}

func newMenuSearch() *StringSearch[int] {
	s := NewStringSearch[int](nil, HeuristicFirstGroup)
	s.Add("Add Cube", 0, 0)
	s.Add("Add Cylinder", 1, 0)
	s.Add("Add Camera", 2, 0)
	s.Add("Apply Scale", 3, 0)
	s.Add("Delete", 4, 0)
	return s
}

func TestSearchAdCuFindsAddCubeFirst(t *testing.T) {
	results := newMenuSearch().Query("ad cu")
	// Apply Scale matches too: "ad"~"apply" and "cu"~"scale", both at
	// distance 2 (the sliding window finds scale's inner c)
	require.Equal(t, []int{0, 1, 2, 3}, results)
	require.ElementsMatch(t, []int{1, 2}, results[1:3])
}

func TestSearchInitials(t *testing.T) {
	s := NewStringSearch[string](nil, HeuristicFirstGroup)
	s.Add("Mark Sharp from Vertices", "msfv-target", 0)
	s.Add("rotate edge ccw", "rocc-target", 0)
	s.Add("select boundary", "bose-target", 0)

	require.Equal(t, []string{"msfv-target"}, s.Query("msfv"))
	require.Equal(t, []string{"rocc-target"}, s.Query("rocc"))
	// word order matters: "bose" does not match "select boundary"
	require.Empty(t, s.Query("bose"))
}

func TestSearchWeightsAndDeprecated(t *testing.T) {
	s := NewStringSearch[string](nil, HeuristicFirstGroup)
	s.Add("old thing (deprecated)", "dep", 0)
	s.Add("new thing", "new", 0)
	results := s.Query("thing")
	require.Len(t, results, 2)
	require.Equal(t, "new", results[0]) // deprecated sorts to the bottom

	w := NewStringSearch[string](nil, HeuristicFirstGroup)
	w.Add("cub", "a", 0)
	w.Add("cud", "b", 5) // larger weight breaks the length tie
	require.Equal(t, []string{"b", "a"}, w.Query("cu"))
}

func TestSearchRecentCache(t *testing.T) {
	RecentSearchesEnable(true)
	defer RecentSearchesEnable(true)
	RecentSearchesClear()
	defer RecentSearchesClear()

	AddRecentSearch("Add Cube")
	s := NewStringSearch[int](RecentSearchesCache(), HeuristicFirstGroup)
	s.Add("Add Cube", 0, 0)
	s.Add("Add Cylinder", 1, 0)
	// a short query prefers recently used items
	require.Equal(t, 0, s.Query("a")[0])

	// the empty query lists everything, recents first; recentTime is
	// captured when items are added, so build the search after them
	AddRecentSearch("Add Cylinder")
	s = NewStringSearch[int](RecentSearchesCache(), HeuristicFirstGroup)
	s.Add("Add Cube", 0, 0)
	s.Add("Add Cylinder", 1, 0)
	results := s.Query("")
	require.Equal(t, 1, results[0])
	require.Equal(t, 0, results[1])
}

func TestRecentSearchesSaveLoad(t *testing.T) {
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
	// getline semantics: no phantom empty-string entry from the
	// trailing newline, so the next add gets time 2, not 3
	_, ok := RecentSearchesCache().LogicalTimeByStr[""]
	require.False(t, ok)
	AddRecentSearch("third")
	require.Equal(t, 2, RecentSearchesCache().LogicalTimeByStr["third"])

	// save -> load -> save is byte-identical
	require.NoError(t, RecentSearchesSave(path))
	data2, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "first\nsecond\nthird\n", string(data2))
}

func TestTextUndoStack(t *testing.T) {
	u := NewTextUndo()
	_, _, ok := u.Undo(-1)
	require.False(t, ok) // nothing pushed yet

	u.Push("hello", 1)
	u.Push("hello world", 5)

	text, cursor, ok := u.Undo(-1)
	require.True(t, ok)
	require.Equal(t, "hello", text)
	require.Equal(t, 1, cursor)

	_, _, ok = u.Undo(-1)
	require.False(t, ok) // cannot step before the first state

	text, _, ok = u.Undo(1)
	require.True(t, ok)
	require.Equal(t, "hello world", text)

	// a push clears the redo history
	_, _, ok = u.Undo(-1)
	require.True(t, ok)
	u.Push("hello!", 6)
	_, _, ok = u.Undo(1)
	require.False(t, ok) // redo was pruned
	text, _, ok = u.Undo(-1)
	require.True(t, ok)
	require.Equal(t, "hello", text)
}

func TestCalcFloatPrecision(t *testing.T) {
	require.Equal(t, 2, CalcFloatPrecision(2, 0.5))     // not a small value
	require.Equal(t, 2, CalcFloatPrecision(2, 0.0))     // zero: unchanged
	require.Equal(t, 4, CalcFloatPrecision(2, 0.00001)) // the round-digit case
	require.Equal(t, 6, CalcFloatPrecision(2, 0.0000123456))
	require.Equal(t, 6, CalcFloatPrecision(6, 0.00001)) // prec wins when larger
	require.Equal(t, 6, CalcFloatPrecision(99, 5.0))    // clamped to the max
}

func TestCountCodePointsMatchesC(t *testing.T) {
	require.Equal(t, 2, countCodePoints("ab"))
	require.Equal(t, 1, countCodePoints("a\x00b"), "stops at an embedded NUL")
	require.Equal(t, 1, countCodePoints("a\xc3"), "drops a sequence crossing the end")
	require.Equal(t, 2, countCodePoints("a\xc3\xa9"))
}

func TestRecentSearchesClearInPlace(t *testing.T) {
	RecentSearchesClear()
	c := RecentSearchesCache()
	AddRecentSearch("x")
	require.Contains(t, c.LogicalTimeByStr, "x")
	RecentSearchesClear()
	require.Empty(t, c.LogicalTimeByStr, "a held pointer sees the clear")
	require.Same(t, c, RecentSearchesCache())
}

func TestQueryTieBreakOrdering(t *testing.T) {
	s := NewStringSearch[int](nil, HeuristicFirstGroup)
	for i, str := range []string{"cube a", "cube", "cubes long", "cube x", "cube y"} {
		s.Add(str, i, 0)
	}
	require.Equal(t, []int{1, 0, 3, 4, 2}, s.Query("cube"))

	w := NewStringSearch[int](nil, HeuristicFirstGroup)
	w.Add("cube a", 0, 0)
	w.Add("cube b", 1, 2)
	w.Add("cube c", 2, 1)
	w.Add("cube d", 3, 2)
	require.Equal(t, []int{1, 3, 2, 0}, w.Query("cube"))
}

func TestQueryRecentOrdering(t *testing.T) {
	RecentSearchesClear()
	t.Cleanup(RecentSearchesClear)
	AddRecentSearch("cube c")
	AddRecentSearch("cube b")
	s := NewStringSearch[int](RecentSearchesCache(), HeuristicFirstGroup)
	for i, str := range []string{"cube a", "cube b", "cube c", "cube d"} {
		s.Add(str, i, 0)
	}
	require.Equal(t, []int{1, 2, 0, 3}, s.Query("c"))
}

func TestRecentSearchesLoadLimits(t *testing.T) {
	RecentSearchesClear()
	t.Cleanup(RecentSearchesClear)
	require.NoError(t, RecentSearchesLoad(t.TempDir()+"/missing"))

	path := filepath.Join(t.TempDir(), "recent")
	require.NoError(t, os.WriteFile(path, []byte(strings.Repeat("x\n", 5)+numberedLines(maxRecentLines+50)), 0o600))
	require.NoError(t, RecentSearchesLoad(path))
	require.Len(t, RecentSearchesCache().LogicalTimeByStr, maxRecentLines)
}

func TestExprMaxStackRejectedAtParse(t *testing.T) {
	_, err := ParseExpr(strings.Repeat("1+(", 1100)+"1"+strings.Repeat(")", 1100), nil)
	require.Error(t, err)
}

func numberedLines(n int) string {
	var b strings.Builder
	for i := range n {
		b.WriteString(strconv.Itoa(i) + "\n")
	}
	return b.String()
}
