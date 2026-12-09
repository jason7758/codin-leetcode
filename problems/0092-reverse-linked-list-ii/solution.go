package reversebetween

// ListNode 是单链表节点（LeetCode 标准定义）
type ListNode struct {
	Val  int
	Next *ListNode
}

// ReverseBetween 反转从位置 left 到位置 right 的链表节点，返回反转后的链表
// 位置下标从 1 开始计数
//
// 思路：dummy 节点 + 头插法
//  1. dummy 让 prev 永不为 nil，从而消除 left == 1 的边界特判
//  2. prev 走 left-1 步，落在「区间前驱」上
//  3. cur = prev.Next 是区间第一个节点，反转后它会变成区间的「尾」，位置不再移动
//  4. 循环 right-left 次，每轮把 cur 后面的节点插到 prev 后面（即区间头部）
func ReverseBetween(head *ListNode, left int, right int) *ListNode {
	if head == nil || left == right {
		return head
	}

	dummy := &ListNode{Next: head}

	// 找到区间前驱：left == 1 时循环不执行，prev 就是 dummy
	prev := dummy
	for i := 1; i < left; i++ {
		prev = prev.Next
	}

	cur := prev.Next // 区间第一个节点，反转后会成为区间尾

	// 区间长度是 right-left+1，但第一个节点不动，所以只移动 right-left 次
	for i := 0; i < right-left; i++ {
		next := cur.Next      // ① 先摘出要前移的节点
		cur.Next = next.Next  // ② cur 跳过 next
		next.Next = prev.Next // ③ next 指向当前区间头
		prev.Next = next      // ④ 前驱接上新的区间头
	}

	return dummy.Next
}
