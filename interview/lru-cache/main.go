package main

import (
	"container/list"
	"fmt"
	"sync"
)

// ============================================================
// 方式一：container/list 标准库版（面试可以快速写出来）
// ============================================================

// entry 存在链表节点里的数据，必须带 key —— 淘汰时要用它去删 map
type entry struct {
	key   string
	value int
}

// LRUCache 哈希表 + 双向链表
//
//	链表头部 = 最近使用过，链表尾部 = 最久未使用（淘汰就删尾部）
//	map 存 key → 链表节点指针，用来 O(1) 定位
type LRUCache struct {
	mu       sync.Mutex
	capacity int
	ll       *list.List
	items    map[string]*list.Element
}

func NewLRUCache(capacity int) *LRUCache {
	return &LRUCache{
		capacity: capacity,
		ll:       list.New(),
		items:    make(map[string]*list.Element),
	}
}

func (c *LRUCache) Get(key string) (int, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	el, ok := c.items[key]
	if !ok {
		return 0, false
	}
	c.ll.MoveToFront(el) // 命中即刷新为"最近使用"
	return el.Value.(*entry).value, true
}

func (c *LRUCache) Put(key string, value int) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.capacity <= 0 {
		return
	}

	// key 已存在：更新值 + 提到最前
	if el, ok := c.items[key]; ok {
		el.Value.(*entry).value = value
		c.ll.MoveToFront(el)
		return
	}

	// 容量满了：先淘汰最久未使用的（链表尾部）
	if c.ll.Len() >= c.capacity {
		c.removeOldest()
	}

	el := c.ll.PushFront(&entry{key: key, value: value})
	c.items[key] = el
}

func (c *LRUCache) removeOldest() {
	back := c.ll.Back()
	if back == nil {
		return
	}
	c.ll.Remove(back)
	delete(c.items, back.Value.(*entry).key) // 关键：必须用节点里的 key 删 map
}

func (c *LRUCache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ll.Len()
}

// Keys 返回从"最近使用"到"最久未使用"的 key 顺序，方便观察淘汰行为
func (c *LRUCache) Keys() []string {
	c.mu.Lock()
	defer c.mu.Unlock()

	keys := make([]string, 0, c.ll.Len())
	for el := c.ll.Front(); el != nil; el = el.Next() {
		keys = append(keys, el.Value.(*entry).key)
	}
	return keys
}

// ============================================================
// 方式二：手写双向链表版（面试真正要手写的东西）
// 加了 head / tail 两个哨兵节点，省掉大量 nil 判断
// ============================================================

type node struct {
	key, value int
	prev, next *node
}

type LRU struct {
	mu       sync.Mutex
	capacity int
	size     int
	head     *node // 哨兵，head.next 才是真正的"最近使用"
	tail     *node // 哨兵，tail.prev 才是真正的"最久未使用"
	cache    map[int]*node
}

func NewLRU(capacity int) *LRU {
	head, tail := &node{}, &node{}
	head.next = tail
	tail.prev = head
	return &LRU{
		capacity: capacity,
		head:     head,
		tail:     tail,
		cache:    make(map[int]*node),
	}
}

// remove 把节点从链表中摘掉
func (l *LRU) remove(n *node) {
	n.prev.next = n.next
	n.next.prev = n.prev
}

// pushFront 把节点插到链表头部（标记为最近使用）
func (l *LRU) pushFront(n *node) {
	n.prev = l.head
	n.next = l.head.next
	l.head.next.prev = n
	l.head.next = n
}

// moveToFront = 先摘掉再插到头
func (l *LRU) moveToFront(n *node) {
	l.remove(n)
	l.pushFront(n)
}

func (l *LRU) Get(key int) (int, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	n, ok := l.cache[key]
	if !ok {
		return 0, false
	}
	l.moveToFront(n)
	return n.value, true
}

func (l *LRU) Put(key, value int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.capacity <= 0 {
		return
	}

	if n, ok := l.cache[key]; ok {
		n.value = value
		l.moveToFront(n)
		return
	}

	// 满了先淘汰尾部
	if l.size >= l.capacity {
		oldest := l.tail.prev
		l.remove(oldest)
		delete(l.cache, oldest.key)
		l.size--
	}

	n := &node{key: key, value: value}
	l.pushFront(n)
	l.cache[key] = n
	l.size++
}

func (l *LRU) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.size
}

// Keys 从"最近使用"到"最久未使用"列出 key
func (l *LRU) Keys() []int {
	l.mu.Lock()
	defer l.mu.Unlock()

	keys := make([]int, 0, l.size)
	for n := l.head.next; n != l.tail; n = n.next {
		keys = append(keys, n.key)
	}
	return keys
}

// ============================================================
// 演示
// ============================================================

func main() {
	demoListVersion()
	demoHandwrittenVersion()
	demoConcurrent()
}

func demoListVersion() {
	fmt.Println("===== 方式一：container/list 版，容量 2 =====")
	c := NewLRUCache(2)

	c.Put("a", 1)
	fmt.Printf("put(a,1)   → keys=%v\n", c.Keys())

	c.Put("b", 2)
	fmt.Printf("put(b,2)   → keys=%v\n", c.Keys())

	v, ok := c.Get("a")
	fmt.Printf("get(a)     → value=%d, ok=%v （a 变成最近使用）keys=%v\n", v, ok, c.Keys())

	c.Put("c", 3) // 容量已满，淘汰最久未使用的 b
	fmt.Printf("put(c,3)   → keys=%v （b 被淘汰）\n", c.Keys())

	_, ok = c.Get("b")
	fmt.Printf("get(b)     → ok=%v （已被淘汰）\n", ok)

	_, ok = c.Get("zzz")
	fmt.Printf("get(zzz)   → ok=%v （不存在）\n", ok)
	fmt.Println()
}

func demoHandwrittenVersion() {
	fmt.Println("===== 方式二：手写双向链表版，容量 3 =====")
	l := NewLRU(3)

	l.Put(1, 100)
	l.Put(2, 200)
	l.Put(3, 300)
	fmt.Printf("put 1,2,3     → keys=%v\n", l.Keys())

	if v, ok := l.Get(1); ok {
		fmt.Printf("get(1)        → %d, keys=%v （1 提到最前）\n", v, l.Keys())
	}

	l.Put(4, 400) // 淘汰最久未使用的 2
	fmt.Printf("put(4,400)    → keys=%v （2 被淘汰）\n", l.Keys())

	if _, ok := l.Get(2); !ok {
		fmt.Println("get(2)        → 未命中，确认已被淘汰")
	}

	l.Put(1, 111) // key 已存在：更新值，不新增节点
	fmt.Printf("put(1,111)    → keys=%v len=%d （更新而非新增）\n", l.Keys(), l.Len())
	fmt.Println()
}

func demoConcurrent() {
	fmt.Println("===== 并发访问（配合 go run -race 验证无数据竞争）=====")
	c := NewLRUCache(64)
	var wg sync.WaitGroup

	const workers = 16
	const ops = 500
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func(id int) {
			defer wg.Done()
			for i := 0; i < ops; i++ {
				key := fmt.Sprintf("k%d", (id*ops+i)%200)
				c.Put(key, i)
				c.Get(key)
			}
		}(w)
	}
	wg.Wait()

	fmt.Printf("%d 个 goroutine × %d 次读写完成，最终缓存条数 = %d（上限 64）\n", workers, ops, c.Len())
	fmt.Printf("是否没超过容量: %v\n", c.Len() <= 64)
}
