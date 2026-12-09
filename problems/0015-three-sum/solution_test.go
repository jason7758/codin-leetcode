package three_sum

import (
	"reflect"
	"sort"
	"testing"
)

func normalizeTriplets(triplets [][]int) [][]int {
	normalized := make([][]int, len(triplets))

	for i, triplet := range triplets {
		current := append([]int(nil), triplet...)
		sort.Ints(current)
		normalized[i] = current
	}

	sort.Slice(normalized, func(i, j int) bool {
		for k := 0; k < len(normalized[i]) && k < len(normalized[j]); k++ {
			if normalized[i][k] != normalized[j][k] {
				return normalized[i][k] < normalized[j][k]
			}
		}
		return len(normalized[i]) < len(normalized[j])
	})

	return normalized
}

func TestThreeSum(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want [][]int
	}{
		{
			name: "example 1",
			nums: []int{-1, 0, 1, 2, -1, -4},
			want: [][]int{{-1, -1, 2}, {-1, 0, 1}},
		},
		{
			name: "example 2",
			nums: []int{0, 1, 1},
			want: [][]int{},
		},
		{
			name: "example 3",
			nums: []int{0, 0, 0},
			want: [][]int{{0, 0, 0}},
		},
		{
			name: "with duplicates",
			nums: []int{-2, 0, 0, 2, 2},
			want: [][]int{{-2, 0, 2}},
		},
		{
			name: "not enough elements",
			nums: []int{1, 2},
			want: [][]int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ThreeSum(append([]int(nil), tt.nums...))
			if !reflect.DeepEqual(normalizeTriplets(got), normalizeTriplets(tt.want)) {
				t.Errorf("ThreeSum() = %v, want %v", got, tt.want)
			}
		})
	}
}
