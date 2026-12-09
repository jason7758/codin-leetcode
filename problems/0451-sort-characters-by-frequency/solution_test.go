package sortcharsbyfreq

import (
	"reflect"
	"testing"
)

func TestFrequencySort(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want []string // 多个正确答案（频率相同时顺序任意）
	}{
		{
			name: "case 1",
			s:    "tree",
			want: []string{"eert", "eetr"},
		},
		{
			name: "case 2",
			s:    "cccaaa",
			want: []string{"aaaccc", "cccaaa"},
		},
		{
			name: "case 3",
			s:    "Aabb",
			want: []string{"bbAa", "bbaA"},
		},
		{
			name: "case 4: 单字符",
			s:    "z",
			want: []string{"z"},
		},
		{
			name: "case 5: 全部相同",
			s:    "aaaa",
			want: []string{"aaaa"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FrequencySort(tt.s)
			match := false
			for _, w := range tt.want {
				if reflect.DeepEqual(got, w) {
					match = true
					break
				}
			}
			if !match {
				t.Errorf("FrequencySort(%q) = %q, want one of %v", tt.s, got, tt.want)
			}
		})
	}
}
