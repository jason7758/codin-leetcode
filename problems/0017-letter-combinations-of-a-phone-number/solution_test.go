package lettercomb

import (
	"reflect"
	"testing"
)

func TestLetterCombinations(t *testing.T) {
	tests := []struct {
		name   string
		digits string
		want   []string
	}{
		{
			name:   "case 1: LeetCode 官方示例 23",
			digits: "23",
			want:   []string{"ad", "ae", "af", "bd", "be", "bf", "cd", "ce", "cf"},
		},
		{
			name:   "case 2: 空串返回空切片（不是含空串）",
			digits: "",
			want:   []string{},
		},
		{
			name:   "case 3: 单个数字 2",
			digits: "2",
			want:   []string{"a", "b", "c"},
		},
		{
			name:   "case 4: 数字 9 对应 4 个字母",
			digits: "9",
			want:   []string{"w", "x", "y", "z"},
		},
		{
			name:   "case 5: 数字 7 对应 4 个字母",
			digits: "7",
			want:   []string{"p", "q", "r", "s"},
		},
		{
			name:   "case 6: 三个数字，验证顺序与首尾",
			digits: "234",
			want:   []string{"adg", "adh", "adi", "aeg", "aeh", "aei", "afg", "afh", "afi", "bdg", "bdh", "bdi", "beg", "beh", "bei", "bfg", "bfh", "bfi", "cdg", "cdh", "cdi", "ceg", "ceh", "cei", "cfg", "cfh", "cfi"},
		},
		{
			name:   "case 7: 79 组合数 4*4=16，验证数量与首尾",
			digits: "79",
			want:   []string{"pw", "px", "py", "pz", "qw", "qx", "qy", "qz", "rw", "rx", "ry", "rz", "sw", "sx", "sy", "sz"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := LetterCombinations(tt.digits)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("LetterCombinations(%q) = %v, want %v", tt.digits, got, tt.want)
			}
		})
	}
}

// TestLetterCombinationsCount 只校验组合数量，避免手写全部期望（7/9 各 4 字母）。
func TestLetterCombinationsCount(t *testing.T) {
	cases := []struct {
		digits string
		want   int
	}{
		{"999", 64},  // 4*4*4
		{"79", 16},   // 4*4
		{"2345", 81}, // 3^4
		{"27", 12},   // 3*4
		{"23456789", 3 * 3 * 3 * 3 * 3 * 4 * 3 * 4},
	}
	for _, c := range cases {
		got := LetterCombinations(c.digits)
		if len(got) != c.want {
			t.Errorf("LetterCombinations(%q) len = %d, want %d", c.digits, len(got), c.want)
		}
		// 每个组合长度必须等于数字长度
		for _, s := range got {
			if len(s) != len(c.digits) {
				t.Errorf("LetterCombinations(%q) 出现长度 %d 的组合 %q", c.digits, len(s), s)
			}
		}
	}
}
