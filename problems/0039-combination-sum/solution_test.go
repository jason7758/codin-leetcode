package combinationsum

import (
	"reflect"
	"sort"
	"testing"
)

// normKey 把一个组合排序后拼成字符串，用于无序比较（题目允许任意顺序返回）。
func normKey(combo []int) string {
	cp := append([]int(nil), combo...)
	sort.Ints(cp)
	key := ""
	for _, v := range cp {
		key += "," + itoa(v)
	}
	return key
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func toSet(combos [][]int) map[string]bool {
	m := make(map[string]bool)
	for _, c := range combos {
		m[normKey(c)] = true
	}
	return m
}

func TestCombinationSum(t *testing.T) {
	tests := []struct {
		name       string
		candidates []int
		target     int
		want       [][]int
	}{
		{
			name:       "官方示例1：2,3,6,7 target=7",
			candidates: []int{2, 3, 6, 7},
			target:     7,
			want:       [][]int{{2, 2, 3}, {7}},
		},
		{
			name:       "官方示例2：2,3,5 target=8",
			candidates: []int{2, 3, 5},
			target:     8,
			want:       [][]int{{2, 2, 2, 2}, {2, 3, 3}, {3, 5}},
		},
		{
			name:       "官方示例3：2 target=1 无解",
			candidates: []int{2},
			target:     1,
			want:       [][]int{},
		},
		{
			name:       "单元素可整除：2 target=6",
			candidates: []int{2},
			target:     6,
			want:       [][]int{{2, 2, 2}},
		},
		{
			name:       "单元素不整除：3 target=7 无解",
			candidates: []int{3},
			target:     7,
			want:       [][]int{},
		},
		{
			name:       "未排序输入：3,2,1 target=4（先排序再回溯）",
			candidates: []int{3, 2, 1},
			target:     4,
			want:       [][]int{{1, 1, 1, 1}, {1, 1, 2}, {1, 3}, {2, 2}},
		},
		{
			name:       "大量重复选取：1,2 target=1000",
			candidates: []int{1, 2},
			target:     1000,
			want:       nil, // 只校验数量与组合和，不展开
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CombinationSum(tt.candidates, tt.target)

			// 校验每条组合的和都等于 target，且只用候选集中的元素
			candSet := make(map[int]bool)
			for _, v := range tt.candidates {
				candSet[v] = true
			}
			for _, combo := range got {
				sum := 0
				for _, v := range combo {
					if !candSet[v] {
						t.Fatalf("组合 %v 含候选集外的元素 %d", combo, v)
					}
					sum += v
				}
				if sum != tt.target {
					t.Fatalf("组合 %v 的和 = %d, want %d", combo, sum, tt.target)
				}
			}

			if tt.want == nil {
				// 大 target 用例：只校验数量非零且组合都合法（上面已校验和），不比对具体集合
				if len(got) == 0 {
					t.Fatalf("应有解，但返回空")
				}
				return
			}

			if !reflect.DeepEqual(toSet(got), toSet(tt.want)) {
				t.Errorf("CombinationSum(%v, %d) = %v, want (集合相等) %v",
					tt.candidates, tt.target, got, tt.want)
			}
		})
	}
}
