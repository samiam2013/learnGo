package advanced

import (
	"errors"
)

var ErrInputStringEmpty = errors.New("one or both of the input strings was empty")

func longestSubsequence(a, b string) (string, error) {
	lenA, lenB := len(a), len(b)
	if lenA == 0 || lenB == 0 {
		return "", ErrInputStringEmpty
	}

	// pick the shorter string
	minLen := min(lenA, lenB)
	var short, long string
	switch minLen {
	case lenA:
		short = a
		long = b
	case lenB:
		short = b
		long = a
	default:
		panic("should be impossible for minLen not to match a or b")
	}

	// for each possible length of the shorter string
	for l := len(short); l > 0; l-- {
		// get all the ngrams of the shorter string at that length
		for _, ng := range ngrams(short, l) {
			if contains(long, ng) {
				return ng, nil
			}
		}
	}
	return "", nil // none found
}

func ngrams(s string, l int) []string {
	sections := make([]string, 0)
	for i := 0; i <= len(s)-l; i++ {
		ngram := s[i:(i + l)]
		sections = append(sections, ngram)
	}
	return sections
}

func contains(s, sub string) bool {
	if !bitMaskOverlap(s, sub) {
		return false
	}

	for i := 0; i <= (len(s) - len(sub)); i++ {
		if sub == s[i:(i+len(sub))] {
			return true
		}
	}
	return false
}

// returns true if it's POSSIBLE that substring `sub` is in `s`
func bitMaskOverlap(s, sub string) bool {
	sMask := int64(0)
	for _, b := range []byte(s) {
		sMask = sMask | (1 << (int(b) % 64))
	}
	subMask := int64(0)
	for _, b := range []byte(sub) {
		subMask = subMask | (1 << (int(b) % 64))
	}

	if (subMask & sMask) == subMask {
		return true
	}
	return false
}
