package kthlargest

import "container/heap"

type miniHeap []int

func (h miniHeap) Len() int { return len(h) }

func (h miniHeap) Less(i, j int) bool { return h[i] < h[j] }

func (h miniHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *miniHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *miniHeap) Pop() any {
	old := *h

	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

func FindKthLargestHeap(nums []int, k int) int {
	h := &miniHeap{}

	heap.Init(h)
	for _, v := range nums {
		heap.Push(h, v)
		if h.Len() > k {
			heap.Pop(h)
		}
	}

	return (*h)[0]
}
