package longestsub

import "testing"

func TestLengthOfLongestSubstring(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
	}{
		{
			name: "case 1",
			s:    "abcabcbb",
			want: 3,
		},
		{
			name: "case 2",
			s:    "bbbbb",
			want: 1,
		},
		{
			name: "case 3",
			s:    "pwwkew",
			want: 3,
		},
		{
			name: "case 4: 空串",
			s:    "",
			want: 0,
		},
		{
			name: "case 5: 单字符",
			s:    " ",
			want: 1,
		},
		{
			name: "case 6: 两个重复",
			s:    "au",
			want: 2,
		},
		{
			name: "case 7: 所有唯一",
			s:    "abcdefg",
			want: 7,
		},
		{
			name: "case 8: 字母数字混合",
			s:    "0123456789abcdefghijklmnopqrstuvwxyz",
			want: 36,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := LengthOfLongestSubstring(tt.s)
			if got != tt.want {
				t.Errorf("LengthOfLongestSubstring(%q) = %d, want %d", tt.s, got, tt.want)
			}
		})
	}
}
