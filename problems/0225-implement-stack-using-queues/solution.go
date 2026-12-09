package mystack

// MyStack 用两个队列实现一个后进先出（LIFO）栈。
//
// 设计：
//
//	q1 —— 始终存放栈的全部元素，且队首（front）就是「栈顶」
//	q2 —— 空的辅助队列，仅在 Push 时临时用一下
//
// Push(x) 时：
//  1. 先把 x 放进空的 q2（此时 q2=[x]）
//  2. 把 q1 的所有元素依次搬到 q2 末尾 → q2=[x, 旧栈底..旧栈顶]
//  3. 交换 q1 / q2 → q1 队首变成 x，即新的栈顶
//
// 这样 Pop / Top 永远直接取 q1 队首，都是 O(1)；只有 Push 是 O(n)。
type MyStack struct {
	q1 []int
	q2 []int
}

// NewMyStack 初始化一个空栈。
func NewMyStack() MyStack {
	return MyStack{}
}

// Push 将元素 x 压入栈顶。
func (s *MyStack) Push(x int) {
	s.q2 = append(s.q2, x)
	for len(s.q1) > 0 {
		s.q2 = append(s.q2, s.q1[0])
		s.q1 = s.q1[1:]
	}
	s.q1, s.q2 = s.q2, s.q1 // 交换后 q1 队首 = x
}

// Pop 移除并返回栈顶元素。题目保证调用时栈非空。
func (s *MyStack) Pop() int {
	top := s.q1[0]
	s.q1 = s.q1[1:]
	return top
}

// Top 返回栈顶元素，但不移除。题目保证调用时栈非空。
func (s *MyStack) Top() int {
	return s.q1[0]
}

// Empty 返回栈是否为空。
func (s *MyStack) Empty() bool {
	return len(s.q1) == 0
}
