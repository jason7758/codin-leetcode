package addstrings

// AddStrings 返回两个非负整数字符串之和。
//
// 模拟竖式加法：从最低位开始逐位相加，carry 保存进位，
// 因此支持任意长度（远超 int64 / int 范围）的输入。
// 时间复杂度 O(max(m, n))，空间复杂度 O(max(m, n))。
func AddStrings(num1 string, num2 string) string {
	i, j := len(num1)-1, len(num2)-1
	carry := 0

	capacity := len(num1)
	if len(num2) > capacity {
		capacity = len(num2)
	}
	res := make([]byte, 0, capacity+1) // 最多多出一位进位

	// 注意第三个条件：两个字符串都加完后，还可能剩下最后一次进位
	for i >= 0 || j >= 0 || carry > 0 {
		sum := carry

		if i >= 0 {
			sum += int(num1[i] - '0')
			i--
		}
		if j >= 0 {
			sum += int(num2[j] - '0')
			j--
		}

		res = append(res, byte(sum%10)+'0') // 低位先进
		carry = sum / 10
	}

	// 目前是低位在前，反转后才是正常顺序
	for l, r := 0, len(res)-1; l < r; l, r = l+1, r-1 {
		res[l], res[r] = res[r], res[l]
	}
	return string(res)
}
