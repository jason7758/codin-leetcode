package validparentheses

// IsValid 判断只由括号组成的字符串 s 是否有效
//
// 思路：栈
//  1. 遇到左括号就入栈
//  2. 遇到右括号时，栈顶必须是同类型的左括号，否则无效
//  3. 匹配成功就出栈
//  4. 遍历结束后栈必须为空，否则说明有左括号没闭合
func IsValid(s string) bool {
	stack := make([]byte, 0, len(s))
	pairs := map[byte]byte{')': '(', ']': '[', '}': '{'}

	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(', '[', '{':
			// 左括号入栈
			stack = append(stack, s[i])
		case ')', ']', '}':
			// 栈空或栈顶类型不匹配，直接无效
			if len(stack) == 0 || stack[len(stack)-1] != pairs[s[i]] {
				return false
			}
			// 匹配成功，弹出栈顶
			stack = stack[:len(stack)-1]
		}
	}

	// 还有未闭合的左括号则无效
	return len(stack) == 0
}
