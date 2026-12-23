// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

// StringSearch filters and sorts search items by a query string; each
// item carries user data of type T (StringSearch<T>).
type StringSearch[T any] struct {
	items              []*searchItem[T]
	recentCache        *RecentCache
	mainWordsHeuristic MainWordsHeuristic
}

// Add registers a candidate; weight orders items with equal match score.
func (s *StringSearch[T]) Add(str string, userData T, weight float32) {
	words, wordGroupIDs := ExtractNormalizedWords(str)
	recentTime := -1

	if s.recentCache != nil {
		s.recentCache.Mu.Lock()

		if t, ok := s.recentCache.LogicalTimeByStr[str]; ok {
			recentTime = t
		}

		s.recentCache.Mu.Unlock()
	}

	mainGroupID := 0

	if len(wordGroupIDs) > 0 {
		switch s.mainWordsHeuristic {
		case HeuristicFirstGroup:
		case HeuristicLastGroup:
			mainGroupID = wordGroupIDs[len(wordGroupIDs)-1]
		case HeuristicAll:
			clear(wordGroupIDs)
		}
	}

	mainGroupLength := 0

	for i := range words {
		if wordGroupIDs[i] == mainGroupID {
			mainGroupLength += len(words[i])
		}
	}

	// not checking for the "D" to avoid case problems
	isDeprecated := strings.Contains(str, "eprecated")

	s.items = append(s.items, &searchItem[T]{
		userData:     userData,
		words:        words,
		wordGroupIDs: wordGroupIDs,
		mainGroupID:  mainGroupID,
		mainGroupLen: mainGroupLength,
		totalLen:     len(str),
		weight:       weight,
		recentTime:   recentTime,
		isDeprecated: isDeprecated,
	})
}

// Query filters and sorts all added items; the best matches come
// first, ties keep insertion order unless refined by length, weight
// and recent-ness.
func (s *StringSearch[T]) Query(query string) []T {
	queryWords, _ := ExtractNormalizedWords(query)

	resultIndicesByScore := make(map[float32][]int)
	matches := 0

	for i, item := range s.items {
		if score, ok := scoreQueryAgainstWords(queryWords, item); ok {
			resultIndicesByScore[score] = append(resultIndicesByScore[score], i)
			matches++
		}
	}

	foundScores := slices.SortedFunc(maps.Keys(resultIndicesByScore), func(a, b float32) int {
		return cmp.Compare(b, a)
	})

	results := make([]T, 0, matches)

	for scoreIndex, score := range foundScores {
		indices := resultIndicesByScore[score]

		if scoreIndex == 0 {
			if len(queryWords) > 0 || len(query) > 0 {
				// shorter items are more likely the ones looked for;
				// exact matches outrank their superstrings
				slices.SortFunc(indices, func(a, b int) int {
					ia, ib := s.items[a], s.items[b]

					return cmp.Or(cmp.Compare(ia.mainGroupLen, ib.mainGroupLen),
						cmp.Compare(ia.totalLen, ib.totalLen))
				})
				// then prefer larger weights, keeping equal-weight order
				slices.SortStableFunc(indices, func(a, b int) int {
					return cmp.Compare(s.items[b].weight, s.items[a].weight)
				})
			}

			// a longer query means recents are less likely wanted
			if len(query) <= 1 {
				slices.SortStableFunc(indices, func(a, b int) int {
					return cmp.Compare(s.items[b].recentTime, s.items[a].recentTime)
				})
			}
		}

		for _, index := range indices {
			results = append(results, s.items[index].userData)
		}
	}

	return results
}
