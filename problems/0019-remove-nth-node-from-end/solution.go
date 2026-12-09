package removenth

// ListNode 是单链表节点（LeetCode 标准定义）
type ListNode struct {
	Val  int
	Next *ListNode
}

// RemoveNthFromEnd 删除链表的倒数第 n 个节点，返回新的头节点
//
// 思路：dummy 节点 + 快慢指针拉开 n+1 步差距
//  1. fast 和 slow 都从 dummy 出发
//  2. fast 先单独走 n+1 步，制造差距
//  3. fast / slow 同步前进，直到 fast == nil
//  4. 此时 slow 正好停在「待删除节点的前一个」，改它的 Next 即可
//
// 为什么是 n+1 步而不是 n 步？
//
//	待删除的是倒数第 n 个，我们要停的是它的前驱，也就是倒数第 n+1 个。
func RemoveNthFromEnd(head *ListNode, n int) *ListNode {
	dummy := &ListNode{Next: head}
	fast, slow := dummy, dummy

	// fast 先走 n+1 步，与 slow 拉开差距
	for i := 0; i <= n; i++ {
		fast = fast.Next
	}

	// 同步前进，fast 到 nil 时 slow 正好停在待删除节点的前驱
	for fast != nil {
		fast = fast.Next
		slow = slow.Next
	}

	slow.Next = slow.Next.Next
	return dummy.Next
}
