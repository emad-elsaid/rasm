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

// SearchItem represents a registered search candidate.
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

// MainWordsHeuristic selects which menu path groups receive search priority.
type MainWordsHeuristic int

// Search can prioritize the first, last or all menu path groups.
const (
	HeuristicFirstGroup MainWordsHeuristic = iota
	HeuristicLastGroup
	HeuristicAll
)

func countCodePoints(str string) int {
	// Stop at NUL and ignore a truncated final sequence.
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

// DamerauLevenshtein computes the restricted edit distance (optimal string alignment) between rune sequences.
func DamerauLevenshtein(a, b string) int {
	return runeDistance([]rune(a), []rune(b), max(len(a), len(b)))
}

// Above limit a lower bound suffices to advance the fuzzy search window.
func runeDistance(source, target []rune, limit int) int {
	for len(source) > 0 && len(target) > 0 && source[0] == target[0] {
		source, target = source[1:], target[1:]
	}

	for len(source) > 0 && len(target) > 0 && source[len(source)-1] == target[len(target)-1] {
		source, target = source[:len(source)-1], target[:len(target)-1]
	}

	if len(source) == 0 || len(target) == 0 {
		return len(source) + len(target)
	}

	if len(target) > len(source) {
		source, target = target, source
	}

	if limit < len(source) {
		if bound := unmatchedRunes(source, target); bound > limit {
			return bound
		}
	}

	return bandDistance(source, target, min(limit, len(source)))
}

// Each edit can remove at most one excess rune, including adjacent swaps.
func unmatchedRunes(source, target []rune) int {
	counts := make(map[rune]int)
	for _, r := range target {
		counts[r]++
	}

	unmatched := 0

	for _, r := range source {
		if counts[r] == 0 {
			unmatched++

			continue
		}

		counts[r]--
	}

	return unmatched
}

func bandDistance(source, target []rune, limit int) int {
	rowLen := len(target) + 1
	rows := make([]int, rowLen*3)
	twoRowsBack := rows[:rowLen]
	previous := rows[rowLen : rowLen*2]
	current := rows[rowLen*2:]

	for col := range previous {
		previous[col] = col
	}

	for row, srcRune := range source {
		start := max(0, row-limit)
		end := min(len(target), row+limit+1)

		current[start] = min(row+1, limit+1)

		if end < len(target) {
			current[end+1] = limit + 1
		}

		lowest := current[start]
		for col := start; col < end; col++ {
			dstRune := target[col]
			substitute := previous[col]

			if srcRune != dstRune {
				substitute++
			}

			remove := previous[col+1] + 1
			insert := current[col] + 1
			cost := min(remove, insert, substitute)

			if row > 0 && col > 0 && srcRune == target[col-1] && source[row-1] == dstRune {
				cost = min(cost, twoRowsBack[col-1]+1)
			}

			current[col+1] = cost
			lowest = min(lowest, cost)
		}

		if lowest > limit {
			return limit + 1
		}

		twoRowsBack, previous, current = previous, current, twoRowsBack
	}

	return min(previous[len(target)], limit+1)
}

// GetFuzzyMatchErrors returns the match error count or -1 if no match is close enough.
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
			distance = runeDistance(queryRunes, fullRunes[windowBegin:windowEnd], maxAcceptable)
			if distance <= maxAcceptable {
				return distance
			}
		}

		if windowEnd == fullSize {
			return -1
		}

		// Moving one rune can close at most two edits of the gap to acceptance.
		windowOffset := min(max((distance-maxAcceptable+1)/2, 1), fullSize-windowEnd)

		windowBegin += windowOffset
		windowEnd += windowOffset
	}
}

// ExtractNormalizedWords lowercases words split on spaces, dashes, underscores, slashes and menu arrows, starting a group at each arrow.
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

// matchWordInitials tries to match a query with the first characters of
// words: "msfv" matches "Mark Sharp from Vertices", "seboulo" matches
// "select boundary loop". Word order matters, words can be skipped.
func matchWordInitials[T any](query string, item *searchItem[T], wordMatchMap []int, start int) *initialsMatch {
	var best, candidate initialsMatch

	bestScore := -1

	for start < len(item.words) {
		candidate.matchedWordIndices = candidate.matchedWordIndices[:0]

		ok := candidate.match(query, item.words, wordMatchMap, start)

		if len(candidate.matchedWordIndices) == 0 {
			break
		}

		start = candidate.matchedWordIndices[0] + 1

		if !ok {
			continue
		}

		score := candidate.countMainGroupMatches(item)
		if score == len(candidate.matchedWordIndices) {
			return &candidate
		}

		if score > bestScore {
			bestScore = score
			best, candidate = candidate, best
		}
	}

	if bestScore < 0 {
		return nil
	}

	return &best
}

func (m *initialsMatch) match(query string, words []string, wordMatchMap []int, wordIndex int) bool {
	byteOffset := 0

	for _, queryUnicode := range query {
		for {
			if wordIndex >= len(words) {
				return false
			}

			// skip words the caller does not want us to use
			if wordMatchMap[wordIndex] != unusedWord {
				wordIndex++

				continue
			}

			charUnicode, size := utf8.DecodeRuneInString(words[wordIndex][byteOffset:])
			if size != 0 && queryUnicode == charUnicode {
				byteOffset += size

				m.matchedWordIndices = append(m.matchedWordIndices, wordIndex)

				break
			}

			// no match in this word: go to the beginning of the next
			wordIndex++

			byteOffset = 0
		}
	}

	return true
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

	return total - wordOrderPenalty(wordMatchMap), true
}

func wordOrderPenalty(wordMatchMap []int) float32 {
	var penalty float32

	prev := unusedWord
	for _, index := range wordMatchMap {
		if index == unusedWord {
			continue
		}

		if prev > index {
			penalty++
		}

		prev = index
	}

	return penalty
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
