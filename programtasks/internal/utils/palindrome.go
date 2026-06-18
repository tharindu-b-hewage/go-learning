package utils

import (
	"unicode"
	"unicode/utf8"
)

// IsPalindrome returns if the given string is a palindrome or not. Which means it should read the same forward and
// backwards. Ignore case and non-letter/digit runes.
func IsPalindrome(s string) bool {
	r := []rune(s)
	left := 0
	right := len(r) - 1

	for left < right {
		lRune := r[left]
		rRune := r[right]

		var isContinue bool
		if !isValidRune(lRune) {
			left++
			isContinue = true
		}
		if !isValidRune(rRune) {
			right--
			isContinue = true
		}
		if isContinue {
			continue
		}

		if unicode.ToLower(lRune) != unicode.ToLower(rRune) {
			return false
		}
		left++
		right--
	}
	return true
}

func isValidRune(r rune) bool {
	return ('a' <= r && r <= 'z') || ('A' <= r && r <= 'Z') || unicode.IsNumber(r)
}

func IsPalindromeNoConversion(s string) bool {
	left, right := 0, len(s)

	for left < right {
		// Decode the next rune from the left, advancing by its byte width.
		lRune, lSize := utf8.DecodeRuneInString(s[left:])
		// Decode the previous rune from the right.
		rRune, rSize := utf8.DecodeLastRuneInString(s[:right])

		if !isValidRune(lRune) {
			left += lSize
			continue
		}
		if !isValidRune(rRune) {
			right -= rSize
			continue
		}

		if unicode.ToLower(lRune) != unicode.ToLower(rRune) {
			return false
		}

		left += lSize
		right -= rSize
	}
	return true
}
