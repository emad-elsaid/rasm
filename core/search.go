// Blender's fuzzy string search: the engine behind menu search
// ("ad cu" finds Add Cube) and search fields. Faithful port of
// upstream core/intern/string_search.cc, BLI_string_search.hh, and the
// recent-searches cache from kit/intern/blender/interface_string_search.cc.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"cmp"
	"maps"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
)

const menuArrowSep = "▸"

// SearchItem is one registered search candidate (SearchItem).
type searchItem[T any] struct {
	userData     T
	words        []string
	wordGroupIDs []int
	mainGroupID  int
	mainGroupLen int
	totalLen     int
	weight       float32
	recentTime   int
	isDeprecated bool
}

// RecentCache stores a logical time stamp per previously chosen item;
// the higher, the more recently it was selected.
type RecentCache struct {
	Mu               sync.Mutex
	LogicalTimeByStr map[string]int
}

// MainWordsHeuristic picks which word group gets search priority
// (MainWordsHeuristic): menu paths have one group per menu level.
type MainWordsHeuristic int

// Search can prioritize the first, last or all menu path groups.
const (
	HeuristicFirstGroup MainWordsHeuristic = iota
	HeuristicLastGroup
	HeuristicAll
)

// countCodePoints is BLI_strnlen_utf8 over the whole string.
func countCodePoints(str string) int {
	// BLI_strnlen_utf8: stop at NUL, and drop a sequence that crosses the end
	n := 0

	for i := 0; i < len(str); {
		c := str[i]
		if c == 0 {
			break
		}
		step := 1

		switch {
		case c&0xE0 == 0xC0:
			step = 2
		case c&0xF0 == 0xE0:
			step = 3
		case c&0xF8 == 0xF0:
			step = 4
		case c&0xFC == 0xF8:
			step = 5
		case c&0xFE == 0xFC:
			step = 6
		}
		if i+step > len(str) {
			break
		}
		n++
		i += step
	}

	return n
}

// DamerauLevenshtein is damerau_levenshtein_distance: the minimal
// number of deletions, insertions, substitutions and transpositions,
// counted per code point.
func DamerauLevenshtein(a, b string) int {
	return runeDistance([]rune(a), []rune(b))
}

func runeDistance(source, target []rune) int {
	const deletionCost, insertionCost = 1, 1
	const substitutionCost, transpositionCost = 1, 1

	// only three rows of the table are ever needed
	rowLen := len(target) + 1
	rows := make([]int, rowLen*3)
	twoRowsBack := rows[:rowLen]
	previous := rows[rowLen : rowLen*2]
	current := rows[rowLen*2:]

	for col := range previous {
		previous[col] = col * insertionCost
	}

	for row, srcRune := range source {
		current[0] = (row + 1) * deletionCost

		for col, dstRune := range target {
			substitute := previous[col]
			if srcRune != dstRune {
				substitute += substitutionCost
			}

			remove := previous[col+1] + deletionCost
			insert := current[col] + insertionCost
			cost := min(remove, insert, substitute)
			if row > 0 && col > 0 && srcRune == target[col-1] && source[row-1] == dstRune {
				cost = min(cost, twoRowsBack[col-1]+transpositionCost)
			}
			current[col+1] = cost
		}

		twoRowsBack, previous, current = previous, current, twoRowsBack
	}

	return previous[len(target)]
}

// GetFuzzyMatchErrors is get_fuzzy_match_errors: -1 when there is no
// reasonably good match, otherwise the number of errors in the match.
func GetFuzzyMatchErrors(query, full string) int {
	// a perfect partial match returns immediately
	if strings.Contains(full, query) {
		return 0
	}

	querySize := countCodePoints(query)
	fullSize := countCodePoints(full)

	// an empty query (or string) and a single absent character do not match
	if querySize == 0 || fullSize == 0 || querySize == 1 {
		return -1
	}

	maxErrors := querySize/8 + 1

	// a query much longer than the target cannot match
	if querySize-fullSize > maxErrors {
		return -1
	}

	queryRunes := []rune(query)
	fullRunes := []rune(full)
	queryFirst := queryRunes[0]
	querySecond := rune(0)
	if len(queryRunes) > 1 {
		querySecond = queryRunes[1]
	}

	windowSize := min(querySize+maxErrors, fullSize)
	extraChars := max(windowSize-querySize, 0)
	maxAcceptable := maxErrors + extraChars

	windowBegin, windowEnd := 0, windowSize

	for {
		distance := 0
		// expect the first or second query character to be correct;
		// this avoids the expensive distance computation most times
		if c := fullRunes[windowBegin]; c == queryFirst || c == querySecond {
			distance = runeDistance(queryRunes, fullRunes[windowBegin:windowEnd])
			if distance <= maxAcceptable {
				return distance
			}
		}
		if windowEnd == fullSize {
			return -1
		}

		// a distance way too large lets us skip code points: it cannot
		// possibly shrink fast enough
		windowOffset := min(max(distance/2, 1), fullSize-windowEnd)
		windowBegin += windowOffset
		windowEnd += windowOffset
	}
}

// ExtractNormalizedWords splits a string into words and lowercases them
// (extract_normalized_words). Separators are space, dash, underscore,
// slash and the menu arrow; each arrow starts a new word group.
func ExtractNormalizedWords(str string) (words []string, wordGroupIDs []int) {
	isSeparator := func(u rune) bool {
		return u == ' ' || u == '-' || u == '_' || u == '/'
	}

	groupID := 0

	for group := range strings.SplitSeq(strings.ToLower(str), menuArrowSep) {
		for word := range strings.FieldsFuncSeq(group, isSeparator) {
			words = append(words, word)
			wordGroupIDs = append(wordGroupIDs, groupID)
		}
		groupID++
	}

	return words, wordGroupIDs
}

// initialsMatch is the result of matching a query against word initials.
type initialsMatch struct {
	matchedWordIndices []int
}

func (m *initialsMatch) countMainGroupMatches[T any](item *searchItem[T]) int {
	count := 0

	for _, i := range m.matchedWordIndices {
		if item.wordGroupIDs[i] == item.mainGroupID {
			count++
		}
	}

	return count
}

func (m *initialsMatch) betterThan[T any](other *initialsMatch, item *searchItem[T]) bool {
	return m.countMainGroupMatches(item) > other.countMainGroupMatches(item)
}

// matchWordInitials tries to match a query with the first characters of
// words: "msfv" matches "Mark Sharp from Vertices", "seboulo" matches
// "select boundary loop". Word order matters, words can be skipped.
func matchWordInitials[T any](query string, item *searchItem[T], wordMatchMap []int, start int) *initialsMatch {
	if start >= len(item.words) {
		return nil
	}

	match := &initialsMatch{}
	wordIndex := start
	byteOffset := 0
	firstFoundWordIndex := -1

	for _, queryUnicode := range query {
		for {
			// at the end of words without a complete match
			if wordIndex >= len(item.words) {
				if firstFoundWordIndex >= 0 {
					// try starting the match at another word
					return matchWordInitials(query, item, wordMatchMap, firstFoundWordIndex+1)
				}

				return nil
			}

			// skip words the caller does not want us to use
			if wordMatchMap[wordIndex] != unusedWord {
				wordIndex++
				continue
			}

			charUnicode, size := utf8.DecodeRuneInString(item.words[wordIndex][byteOffset:])
			if size != 0 && queryUnicode == charUnicode {
				byteOffset += size
				match.matchedWordIndices = append(match.matchedWordIndices, wordIndex)
				if firstFoundWordIndex == -1 {
					firstFoundWordIndex = wordIndex
				}
				break
			}

			// no match in this word: go to the beginning of the next
			wordIndex++
			byteOffset = 0
		}
	}
	// prefer a better match that starts at a later word
	subMatch := matchWordInitials(query, item, wordMatchMap, firstFoundWordIndex+1)
	if subMatch != nil && subMatch.betterThan(match, item) {
		return subMatch
	}

	return match
}

// getBestWordIndexThatStartsWith picks the word starting with the
// query, shortest first when another remaining query word contains it,
// otherwise the first in the main group.
func getBestWordIndexThatStartsWith[T any](
	query string,
	item *searchItem[T],
	wordMatchMap []int,
	remainingQueryWords []string,
) int {
	// picking a longer word can starve a remaining query word that
	// contains this one, so the shortest match wins then
	useShortestMatch := slices.ContainsFunc(remainingQueryWords, func(other string) bool {
		return strings.HasPrefix(other, query)
	})

	bestWordIndex := -1

	for i, word := range item.words {
		if wordMatchMap[i] != unusedWord || !strings.HasPrefix(word, query) {
			continue
		}
		if useShortestMatch {
			if bestWordIndex < 0 || len(word) < len(item.words[bestWordIndex]) {
				bestWordIndex = i
			}
			continue
		}
		if item.wordGroupIDs[i] == item.mainGroupID {
			return i
		}
		bestWordIndex = i
	}

	return bestWordIndex
}

func getWordIndexThatFuzzyMatches(query string, words []string, wordMatchMap []int) (wordIndex, errorCount int) {
	for i, word := range words {
		if wordMatchMap[i] != unusedWord {
			continue
		}
		if errors := GetFuzzyMatchErrors(query, word); errors >= 0 {
			return i, errors
		}
	}

	return -1, 0
}

const unusedWord = -1

// scoreQueryAgainstWords checks how well the query words match an item;
// ok is false when it does not match, otherwise the higher the better.
func scoreQueryAgainstWords[T any](queryWords []string, item *searchItem[T]) (score float32, ok bool) {
	// word match map: which query word, if any, each item word matched
	wordMatchMap := make([]int, len(item.words))
	for i := range wordMatchMap {
		wordMatchMap[i] = unusedWord
	}

	// start high, so the final score cannot become negative
	total := float32(1000)
	if item.isDeprecated {
		total = 500
	}

	for queryWordIndex, queryWord := range queryWords {
		// any result word that begins with the query word
		if wordIndex := getBestWordIndexThatStartsWith(queryWord, item, wordMatchMap,
			queryWords[queryWordIndex+1:]); wordIndex >= 0 {
			// a match in the main group gets higher priority
			if item.wordGroupIDs[wordIndex] == item.mainGroupID {
				total += 10
			} else {
				total += 9
			}
			wordMatchMap[wordIndex] = queryWordIndex
			continue
		}
		// word initials
		if match := matchWordInitials(queryWord, item, wordMatchMap, 0); match != nil {
			allMainGroup := match.countMainGroupMatches(item) == len(match.matchedWordIndices)
			if allMainGroup {
				total += 4
			} else {
				total += 3
			}

			for _, i := range match.matchedWordIndices {
				wordMatchMap[i] = queryWordIndex
			}
			continue
		}
		// fuzzy match against words
		if wordIndex, errors := getWordIndexThatFuzzyMatches(queryWord, item.words, wordMatchMap); wordIndex >= 0 {
			total += float32(3 - errors)
			wordMatchMap[wordIndex] = queryWordIndex
			continue
		}

		// the query word matched nothing
		return 0, false
	}

	// penalty when the query words are not in the item's word order
	prev := unusedWord
	for _, index := range wordMatchMap {
		if index == unusedWord {
			continue
		}
		if prev > index {
			total--
		}
		prev = index
	}

	return total, true
}

// StringSearch filters and sorts search items by a query string; each
// item carries user data of type T (StringSearch<T>).
type StringSearch[T any] struct {
	items              []*searchItem[T]
	recentCache        *RecentCache
	mainWordsHeuristic MainWordsHeuristic
}

// NewStringSearch takes the optional recent cache and the group
// heuristic for menu paths.
func NewStringSearch[T any](recentCache *RecentCache, heuristic MainWordsHeuristic) *StringSearch[T] {
	return &StringSearch[T]{recentCache: recentCache, mainWordsHeuristic: heuristic}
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

const maxQueryRunes = 256

// Query filters and sorts all added items; the best matches come
// first, ties keep insertion order unless refined by length, weight
// and recent-ness.
func (s *StringSearch[T]) Query(query string) []T {
	if r := []rune(query); len(r) > maxQueryRunes {
		query = string(r[:maxQueryRunes])
	}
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
