// Blender's fuzzy string search: the engine behind menu search
// ("ad cu" finds Add Cube) and search fields. Faithful port of
// upstream core/intern/string_search.cc, BLI_string_search.hh, and the
// recent-searches cache from kit/intern/blender/interface_string_search.cc.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package core

import (
	"cmp"
	"errors"
	"os"
	"slices"
	"strings"
	"sync"
)

// menuArrowSep is the menu path separator (UI_MENU_ARROW_SEP), ▸.
const menuArrowSepUnicode = 0x25B8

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
	LogicalTimeByStr map[string]int
}

// MainWordsHeuristic picks which word group gets search priority
// (MainWordsHeuristic): menu paths have one group per menu level.
type MainWordsHeuristic int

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
	return damerauLevenshtein([]rune(a), []rune(b))
}

func damerauLevenshtein(ra, rb []rune) int {
	const deletionCost, insertionCost = 1, 1
	const substitutionCost, transpositionCost = 1, 1

	sizeA, sizeB := len(ra), len(rb)

	// only three rows of the table are ever needed
	rowLen := sizeB + 1
	rows := make([]int, rowLen*3)
	v0 := rows[0 : rowLen*1]
	v1 := rows[rowLen*1 : rowLen*2]
	v2 := rows[rowLen*2 : rowLen*3]

	for i := range v1 {
		v1[i] = i * insertionCost
	}

	prevUnicodeA := rune(0)
	for i := 0; i < sizeA; i++ {
		v2[0] = (i + 1) * deletionCost
		unicodeA := ra[i]

		prevUnicodeB := rune(0)
		for j := 0; j < sizeB; j++ {
			unicodeB := rb[j]

			// pick the cheapest operation
			newCost := v1[j+1] + deletionCost
			if c := v2[j] + insertionCost; c < newCost {
				newCost = c
			}
			sub := v1[j]
			if unicodeA != unicodeB {
				sub += substitutionCost
			}
			if sub < newCost {
				newCost = sub
			}
			if i > 0 && j > 0 && unicodeA == prevUnicodeB && prevUnicodeA == unicodeB {
				if c := v0[j-1] + transpositionCost; c < newCost {
					newCost = c
				}
			}

			v2[j+1] = newCost
			prevUnicodeB = unicodeB
		}

		// rotate the three rows: (v0, v1, v2) <- (v1, v2, v0)
		v0, v1, v2 = v1, v2, v0
		prevUnicodeA = unicodeA
	}
	return v1[len(v1)-1]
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
			distance = damerauLevenshtein(queryRunes, fullRunes[windowBegin:windowEnd])
			if distance <= maxAcceptable {
				return distance
			}
		}
		if windowEnd == fullSize {
			return -1
		}

		// a distance way too large lets us skip code points: it cannot
		// possibly shrink fast enough
		windowOffset := max(distance/2, 1)
		for i := 0; i < windowOffset && windowEnd < fullSize; i++ {
			windowBegin++
			windowEnd++
		}
	}
}

// extractNormalizedWords splits a string into words and lowercases them
// (extract_normalized_words). Separators are space, dash, underscore,
// slash and the menu arrow; each arrow starts a new word group.
func extractNormalizedWords(str string) (words []string, wordGroupIDs []int) {
	isSeparator := func(u rune) bool {
		return u == ' ' || u == '-' || u == '_' || u == '/' || u == menuArrowSepUnicode
	}

	// the words are substrings of one lowercased copy, as the C copies
	// into its arena; lowering is ASCII and byte-length preserving
	lower := []byte(str)
	for i, c := range lower {
		if c >= 'A' && c <= 'Z' {
			lower[i] = c + 32
		}
	}

	groupID := 0
	inWord := false
	wordStart := 0
	for offset, u := range string(lower) {
		size := len(string(u))
		if isSeparator(u) {
			if inWord {
				words = append(words, string(lower[wordStart:offset]))
				wordGroupIDs = append(wordGroupIDs, groupID)
				inWord = false
			}
		} else if !inWord {
			wordStart = offset
			inWord = true
		}
		if u == menuArrowSepUnicode {
			groupID++
		}
		_ = size
	}
	// the last word may not be followed by a separator
	if inWord {
		words = append(words, string(lower[wordStart:]))
		wordGroupIDs = append(wordGroupIDs, groupID)
	}
	return words, wordGroupIDs
}

// ExtractNormalizedWords is the public form of extract_normalized_words.
func ExtractNormalizedWords(str string) ([]string, []int) {
	return extractNormalizedWords(str)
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
	queryRunes := []rune(query)
	queryIndex := 0
	wordIndex := start
	charIndex := 0
	firstFoundWordIndex := -1

	for queryIndex < len(queryRunes) {
		queryUnicode := queryRunes[queryIndex]
		queryIndex++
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

			word := []rune(item.words[wordIndex])
			// try to match the current character with the current word
			if charIndex < len(word) {
				charUnicode := word[charIndex]
				charIndex++
				if queryUnicode == charUnicode {
					match.matchedWordIndices = append(match.matchedWordIndices, wordIndex)
					if firstFoundWordIndex == -1 {
						firstFoundWordIndex = wordIndex
					}
					break
				}
			}

			// no match in this word: go to the beginning of the next
			wordIndex++
			charIndex = 0
		}
	}
	// prefer a better match that starts at a later word
	if subMatch := matchWordInitials(query, item, wordMatchMap, firstFoundWordIndex+1); subMatch != nil {
		if subMatch.betterThan(match, item) {
			return subMatch
		}
	}
	return match
}

// getBestWordIndexThatStartsWith picks the word starting with the
// query, shortest first when another remaining query word contains it,
// otherwise the first in the main group.
func getBestWordIndexThatStartsWith[T any](query string, item *searchItem[T], wordMatchMap []int, remainingQueryWords []string) int {
	// picking a longer word can starve a remaining query word that
	// contains this one, so the shortest match wins then
	useShortestMatch := false
	for _, other := range remainingQueryWords {
		if strings.HasPrefix(other, query) {
			useShortestMatch = true
			break
		}
	}

	bestWordSize := int(^uint32(0) >> 1) // INT32_MAX
	bestWordIndex := -1
	bestWordInMainGroup := false
	for i, word := range item.words {
		if wordMatchMap[i] != unusedWord {
			continue
		}
		wordInMainGroup := item.wordGroupIDs[i] == item.mainGroupID
		if strings.HasPrefix(word, query) {
			foundNewBest := false
			if useShortestMatch {
				if len(word) < bestWordSize {
					foundNewBest = true
				}
			} else if !bestWordInMainGroup {
				foundNewBest = true
			}
			if foundNewBest {
				bestWordIndex = i
				bestWordSize = len(word)
				bestWordInMainGroup = wordInMainGroup
			}
		}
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
	var matchIndices []int
	for _, index := range wordMatchMap {
		if index != unusedWord {
			matchIndices = append(matchIndices, index)
		}
	}
	for i := 0; i+1 < len(matchIndices); i++ {
		if matchIndices[i] > matchIndices[i+1] {
			total -= 1
		}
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
	words, wordGroupIDs := extractNormalizedWords(str)
	recentTime := -1
	if s.recentCache != nil {
		recentMu.Lock()
		if t, ok := s.recentCache.LogicalTimeByStr[str]; ok {
			recentTime = t
		}
		recentMu.Unlock()
	}
	mainGroupID := 0
	if len(wordGroupIDs) > 0 {
		switch s.mainWordsHeuristic {
		case HeuristicFirstGroup:
			mainGroupID = 0
		case HeuristicLastGroup:
			mainGroupID = wordGroupIDs[len(wordGroupIDs)-1]
		case HeuristicAll:
			mainGroupID = 0
			for i := range wordGroupIDs {
				wordGroupIDs[i] = 0
			}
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
const maxQueryRunes = 256

func (s *StringSearch[T]) Query(query string) []T {
	if r := []rune(query); len(r) > maxQueryRunes {
		query = string(r[:maxQueryRunes])
	}
	queryWords, _ := extractNormalizedWords(query)

	// score every item
	allScores := make([]*float32, len(s.items))
	for i, item := range s.items {
		if score, ok := scoreQueryAgainstWords(queryWords, item); ok {
			allScores[i] = &score
		}
	}

	// group matching items by score
	resultIndicesByScore := map[float32][]int{}
	for i, score := range allScores {
		if score != nil {
			resultIndicesByScore[*score] = append(resultIndicesByScore[*score], i)
		}
	}
	foundScores := make([]float32, 0, len(resultIndicesByScore))
	for score := range resultIndicesByScore {
		foundScores = append(foundScores, score)
	}
	slices.SortFunc(foundScores, func(a, b float32) int { return cmp.Compare(b, a) })

	var sortedIndices []int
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
		sortedIndices = append(sortedIndices, indices...)
	}

	results := make([]T, 0, len(sortedIndices))
	for _, index := range sortedIndices {
		results = append(results, s.items[index].userData)
	}
	return results
}

// -- the recent-searches cache (interface_string_search.cc) --------------

var (
	recentMu               sync.Mutex
	recentSearchesDisabled bool
	recentSearchesClock    int
	recentSearches         = &RecentCache{LogicalTimeByStr: map[string]int{}}
)

// RecentSearchesEnable is BK_recent_searches_enable.
func RecentSearchesEnable(enabled bool) {
	recentMu.Lock()
	defer recentMu.Unlock()
	recentSearchesDisabled = !enabled
}

// RecentSearchesClear is BK_recent_searches_clear: the cache object is a
// singleton, cleared in place (a held pointer sees the clear).
func RecentSearchesClear() {
	recentMu.Lock()
	defer recentMu.Unlock()
	clearRecent()
}

func clearRecent() {
	recentSearchesClock = 0
	if recentSearches == nil {
		recentSearches = &RecentCache{LogicalTimeByStr: map[string]int{}}
		return
	}
	for k := range recentSearches.LogicalTimeByStr {
		delete(recentSearches.LogicalTimeByStr, k)
	}
}

// AddRecentSearch is bk_search_recent_add: the chosen item ranks first
// for short queries afterwards.
func AddRecentSearch(chosen string) {
	recentMu.Lock()
	defer recentMu.Unlock()
	if recentSearchesDisabled {
		return
	}
	recentSearches.LogicalTimeByStr[chosen] = recentSearchesClock
	recentSearchesClock++
}

// RecentSearchesCache is bk_search_recent_cache: nil when disabled.
func RecentSearchesCache() *RecentCache {
	recentMu.Lock()
	defer recentMu.Unlock()
	if recentSearchesDisabled {
		return nil
	}
	return recentSearches
}

// RecentSearchesSave is BK_recent_searches_save: one item per line,
// oldest first; no file when the cache is empty.
func RecentSearchesSave(path string) error {
	recentMu.Lock()
	defer recentMu.Unlock()
	if recentSearchesDisabled || path == "" || len(recentSearches.LogicalTimeByStr) == 0 {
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
	return writeFile(path, []byte(b.String()), 0o644)
}

// RecentSearchesLoad is BK_recent_searches_load.
func RecentSearchesLoad(path string) error {
	recentMu.Lock()
	defer recentMu.Unlock()
	if recentSearchesDisabled || path == "" {
		return nil
	}
	// a load resets the clock and reads one entry per line, as
	// std::getline: no phantom entry for the trailing newline
	recentSearchesClock = 0
	clearRecent()
	data, err := readFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(data) > maxRecentBytes {
		data = data[len(data)-maxRecentBytes:]
	}
	lines := strings.Split(string(data), "\n")
	if len(lines) > maxRecentLines {
		lines = lines[len(lines)-maxRecentLines:]
	}
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	for _, line := range lines {
		recentSearches.LogicalTimeByStr[line] = recentSearchesClock
		recentSearchesClock++
	}
	return nil
}

const (
	maxRecentBytes = 1 << 20
	maxRecentLines = 10000
)

// readFile and writeFile go through os directly.
var (
	readFile  = os.ReadFile
	writeFile = os.WriteFile
)
