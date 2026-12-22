// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for the search and precision ports.

package core

import (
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

	words, groups = ExtractNormalizedWords("ÄPFEL Straße")
	require.Equal(t, []string{"äpfel", "straße"}, words)
	require.Equal(t, []int{0, 0}, groups)
}

func TestDamerauLevenshtein(t *testing.T) {
	require.Equal(t, 0, DamerauLevenshtein("something", "something"))
	require.Equal(t, 1, DamerauLevenshtein("ca", "ac")) // transposition
	require.Equal(t, 1, DamerauLevenshtein("hello", "hell"))
	require.Equal(t, 1, DamerauLevenshtein("ab", "b")) // one deletion
	require.Equal(t, 3, DamerauLevenshtein("", "abc"))
	require.Equal(t, 1, DamerauLevenshtein("é", "e"))
}

func TestGetFuzzyMatchErrors(t *testing.T) {
	t.Run("AdjacentWindowAtThreshold", func(t *testing.T) {
		require.Equal(t, 4, GetFuzzyMatchErrors("abcdefgh", "aabXdeYfZWhQ"))
	})

	t.Run("LongDivergentSuffix", func(t *testing.T) {
		prefix := strings.Repeat("a", 256)
		require.Equal(
			t,
			-1,
			GetFuzzyMatchErrors(prefix+strings.Repeat("c", 100000), prefix+strings.Repeat("b", 100000)),
		)
	})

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

func TestStringSearch_Query(t *testing.T) {
	t.Run("LongInitials", func(t *testing.T) {
		s := NewStringSearch[int](nil, HeuristicFirstGroup)
		s.Add(strings.Repeat("a ", 32768), 1, 0)
		require.Equal(t, []int{1}, s.Query(strings.Repeat("a", 16384)))
	})

	t.Run("LongQuerySuffix", func(t *testing.T) {
		s := NewStringSearch[int](nil, HeuristicFirstGroup)
		prefix := strings.Repeat("a", 256)
		s.Add(prefix, 1, 0)
		s.Add(prefix+" unique", 2, 0)
		require.Equal(t, []int{2}, s.Query(prefix+" unique"))
	})

	t.Run("SearchAdCuFindsAddCubeFirst", func(t *testing.T) {
		results := newMenuSearch().Query("ad cu")
		// Apply Scale matches too: "ad"~"apply" and "cu"~"scale", both at
		// distance 2 (the sliding window finds scale's inner c)
		require.Equal(t, []int{0, 1, 2, 3}, results)
		require.ElementsMatch(t, []int{1, 2}, results[1:3])
	})

	t.Run("SearchInitials", func(t *testing.T) {
		s := NewStringSearch[string](nil, HeuristicFirstGroup)
		s.Add("Mark Sharp from Vertices", "msfv-target", 0)
		s.Add("rotate edge ccw", "rocc-target", 0)
		s.Add("select boundary", "bose-target", 0)

		require.Equal(t, []string{"msfv-target"}, s.Query("msfv"))
		require.Equal(t, []string{"rocc-target"}, s.Query("rocc"))
		// word order matters: "bose" does not match "select boundary"
		require.Empty(t, s.Query("bose"))
	})

	t.Run("SearchWeightsAndDeprecated", func(t *testing.T) {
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
	})

	t.Run("QueryTieBreakOrdering", func(t *testing.T) {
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
	})
}

func TestCountCodePoints(t *testing.T) {
	require.Equal(t, 2, countCodePoints("ab"))
	require.Equal(t, 1, countCodePoints("a\x00b"), "stops at an embedded NUL")
	require.Equal(t, 1, countCodePoints("a\xc3"), "drops a sequence crossing the end")
	require.Equal(t, 2, countCodePoints("a\xc3\xa9"))
}
