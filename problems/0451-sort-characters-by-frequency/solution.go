package sortcharsbyfreq

import (
	"sort"
	"strings"
)

// FrequencySort 根据字符出现频率降序排序字符串
// 你需要实现这个函数
func FrequencySort(s string) string {
	freq := make(map[rune]int)

	for _, r := range s {
		freq[r]++
	}
	runes := []rune(s)
	sort.Slice(runes, func(i, j int) bool {
		if freq[runes[i]] != freq[runes[j]] {
			return freq[runes[i]] > freq[runes[j]] // 频率高的在前
		}
		return runes[i] < runes[j] // 频率相同按字典序（或任意序）
	})

	var result strings.Builder

	for _, r := range runes {
		result.WriteRune(r)
	}

	return result.String()
}
