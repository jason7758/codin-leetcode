/*
 * @Author: zhanglijie
 * @Date: 2026-08-31 23:12:11
 * @LastEditTime: 2026-08-31 23:46:59
 * @LastEditors: zhanglijie
 * @Description:
 * @FilePath: /codin-leetcode/problems/0003-longest-substring-without-repeating-characters/solution_test.go
 * 可以输入预定的版权声明、个性签名、空行等
 */
package longest_substring_without_repeating_characters

import "testing"

func TestLengthOfLongestSubstring(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
	}{
		{
			name: "example 1",
			s:    "abcabcbb",
			want: 3,
		},
		{
			name: "example 2",
			s:    "bbbbb",
			want: 1,
		},
		{
			name: "example 3",
			s:    "pwwkew",
			want: 3,
		},
		{
			name: "empty string",
			s:    "",
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := LengthOfLongestSubstring(tt.s)
			if got != tt.want {
				t.Errorf("LengthOfLongestSubstring() = %d, want %d", got, tt.want)
			}
		})
	}
}
