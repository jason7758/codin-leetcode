package validpalindrome

import (
	"strings"
	"unicode"
)

func isPalindrome(s string) bool {
	runes := []rune(s)
	left, right := 0, len(runes)-1

	for left < right {
		// 跳过非字母和非数字字符
		for left < right && !unicode.IsLetter(runes[left]) && !unicode.IsDigit(runes[left]) {
			left++
		}
		for left < right && !unicode.IsLetter(runes[right]) && !unicode.IsDigit(runes[right]) {
			right--
		}

		if left < right && !strings.EqualFold(string(runes[left]), string(runes[right])) {
			return false
		}
		left++
		right--
	}

	return true

}
