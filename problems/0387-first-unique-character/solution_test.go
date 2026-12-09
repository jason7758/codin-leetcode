package firstunique

import "testing"

func TestFirstUniqChar(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
	}{
		{
			name: "case 1",
			s:    "leetcode",
			want: 0,
		},
		{
			name: "case 2",
			s:    "loveleetcode",
			want: 2,
		},
		{
			name: "case 3",
			s:    "aabb",
			want: -1,
		},
		{
			name: "case 4: 单字符",
			s:    "z",
			want: 0,
		},
		{
			name: "case 5: 全唯一",
			s:    "abcdef",
			want: 0,
		},
		{
			name: "case 6: 重复在尾部",
			s:    "abccba",
			want: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FirstUniqChar(tt.s)
			if got != tt.want {
				t.Errorf("FirstUniqChar(%q) = %d, want %d", tt.s, got, tt.want)
			}
		})
	}
}
