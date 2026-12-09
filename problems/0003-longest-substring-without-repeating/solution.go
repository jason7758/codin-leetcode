package longestsub

// LengthOfLongestSubstring 给定一个字符串，找出其中不含重复字符的最长子串的长度
func LengthOfLongestSubstring(s string) int {

	runes := []rune(s)

	left := 0
	lastSeen := make(map[rune]int, len(runes))
	best := 0

	for right, ch := range runes {
		if idx, ok := lastSeen[ch]; ok && idx >= left {
			left = idx + 1
		}

		lastSeen[ch] = right
		windowLen := right - left + 1
		if windowLen > best {
			best = windowLen
		}
	}

	return best
}
