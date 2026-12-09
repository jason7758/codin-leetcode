package firstunique

// FirstUniqChar 找到字符串中第一个不重复的字符，返回它的下标
// 找不到返回 -1
func FirstUniqChar(s string) int {
	cnt := make(map[rune]int)

	for _, r := range s {
		cnt[r]++
	}

	for i, v := range s {
		if cnt[v] == 1 {
			return i
		}
	}

	return -1
}
