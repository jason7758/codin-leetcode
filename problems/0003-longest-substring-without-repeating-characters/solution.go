/*
 * @Author: zhanglijie
 * @Date: 2026-09-02 08:35:29
 * @LastEditTime: 2026-09-02 08:49:36
 * @LastEditors: zhanglijie
 * @Description:
 * @FilePath: /codin-leetcode/problems/0003-longest-substring-without-repeating-characters/solution.go
 * 可以输入预定的版权声明、个性签名、空行等
 */
package longest_substring_without_repeating_characters

func LengthOfLongestSubstring(s string) int {
	runses := []rune(s)

	left := 0
	lastSeen := make(map[rune]int, len(runses))
	best := 0

	for right, ch := range runses {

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
