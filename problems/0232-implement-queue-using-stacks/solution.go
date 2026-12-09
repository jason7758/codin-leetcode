package myqueue

// MyQueue 用两个栈实现一个先入先出（FIFO）队列。
//
// 设计：
//
//	inStack  —— 入队（Push）直接压这里，栈顶是「最新」的元素
//	outStack —— 出队 / 取队首（Pop / Peek）从这里弹，栈顶是「最旧」的元素
//
// 当 outStack 为空时，把 inStack 里的元素逐个弹出并压进 outStack，
// 这个「倒栈」过程会把顺序反过来，于是 outStack 的栈顶正好就是队首。
// 每个元素最多被 push 两次、pop 两次，所以单次操作均摊 O(1)。
type MyQueue struct {
	inStack  []int
	outStack []int
}

// NewMyQueue 初始化一个空队列。
func NewMyQueue() MyQueue {
	return MyQueue{}
}

// Push 将元素 x 推到队列末尾。
func (q *MyQueue) Push(x int) {
	q.inStack = append(q.inStack, x)
}

// Pop 移除并返回队首元素。题目保证调用时队列非空。
func (q *MyQueue) Pop() int {
	q.moveIfNeeded()
	top := q.outStack[len(q.outStack)-1]
	q.outStack = q.outStack[:len(q.outStack)-1]
	return top
}

// Peek 返回队首元素，但不移除。题目保证调用时队列非空。
func (q *MyQueue) Peek() int {
	q.moveIfNeeded()
	return q.outStack[len(q.outStack)-1]
}

// Empty 返回队列是否为空。
func (q *MyQueue) Empty() bool {
	return len(q.inStack) == 0 && len(q.outStack) == 0
}

// moveIfNeeded 仅在 outStack 为空时，把 inStack 整体搬到 outStack。
// 注意：只在 outStack 空时才搬，否则会打乱先入先出的顺序。
func (q *MyQueue) moveIfNeeded() {
	if len(q.outStack) > 0 {
		return
	}
	for len(q.inStack) > 0 {
		top := q.inStack[len(q.inStack)-1]
		q.inStack = q.inStack[:len(q.inStack)-1]
		q.outStack = append(q.outStack, top)
	}
}
