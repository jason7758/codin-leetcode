/*
 * @Author: zhanglijie
 * @Date: 2026-08-31 22:45:12
 * @LastEditTime: 2026-08-31 23:01:29
 * @LastEditors: zhanglijie
 * @Description:
 * @FilePath: /codin-leetcode/problems/0001-two-sum/solution.go
 * 可以输入预定的版权声明、个性签名、空行等
 */
package twosum

func TwoSum(nums []int, target int) []int {

	seen := make(map[int]int, len(nums))

	for i, num := range nums {
		complement := target - num
		if idx, ok := seen[complement]; ok {
			return []int{idx, i}
		}
		seen[num] = i
	}

	return nil

}
