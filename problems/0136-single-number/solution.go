package singlenumber

func SingleNumberByMap(nums []int) int {

	count := make(map[int]int, len(nums))

	for _, v := range nums {
		count[v]++
	}

	for _, v := range nums {
		if count[v] == 1 {
			return v
		}
	}

	return 0
}
