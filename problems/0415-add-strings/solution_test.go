package addstrings

import (
	"strings"
	"testing"
)

func TestAddStrings(t *testing.T) {
	longNines := strings.Repeat("9", 10000)

	tests := []struct {
		name       string
		num1, num2 string
		want       string
	}{
		{name: "case 1: LeetCode 示例 1", num1: "11", num2: "123", want: "134"},
		{name: "case 2: LeetCode 示例 2", num1: "456", num2: "77", want: "533"},
		{name: "case 3: LeetCode 示例 3", num1: "0", num2: "0", want: "0"},
		{name: "case 4: 图中示例（大数）", num1: "21543655", num2: "4332656442", want: "4354200097"},
		{name: "case 5: 进位产生新的一位", num1: "9", num2: "1", want: "10"},
		{name: "case 6: 连续进位", num1: "999", num2: "9", want: "1008"},
		{name: "case 7: 一方为 0", num1: "0", num2: "123", want: "123"},
		{name: "case 8: 长度相同", num1: "584", num2: "18", want: "602"},
		{name: "case 9: 10000 位全 9 加 1", num1: longNines, num2: "1", want: "1" + strings.Repeat("0", 10000)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AddStrings(tt.num1, tt.num2); got != tt.want {
				t.Errorf("AddStrings(%q, %q) = %q, want %q", tt.num1, tt.num2, got, tt.want)
			}
		})
	}
}
