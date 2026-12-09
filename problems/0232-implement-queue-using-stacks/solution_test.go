package myqueue

import "testing"

// action 描述脚本里的一步操作。checkVal / checkEmpty 标记该步是否需要断言。
type action struct {
	op         string // "push" | "pop" | "peek" | "empty"
	arg        int
	wantVal    int // pop / peek 的期望返回值
	wantEmpty  bool
	checkVal   bool
	checkEmpty bool
}

// runScript 按顺序执行一组操作，校验每一步的返回值。
func runScript(t *testing.T, actions []action) {
	t.Helper()
	q := NewMyQueue()

	for i, a := range actions {
		switch a.op {
		case "push":
			q.Push(a.arg)
		case "pop":
			got := q.Pop()
			if a.checkVal && got != a.wantVal {
				t.Errorf("step %d pop = %d, want %d", i, got, a.wantVal)
			}
		case "peek":
			got := q.Peek()
			if a.checkVal && got != a.wantVal {
				t.Errorf("step %d peek = %d, want %d", i, got, a.wantVal)
			}
		case "empty":
			got := q.Empty()
			if a.checkEmpty && got != a.wantEmpty {
				t.Errorf("step %d empty = %v, want %v", i, got, a.wantEmpty)
			}
		default:
			t.Fatalf("step %d unknown op %q", i, a.op)
		}
	}
}

func TestMyQueue(t *testing.T) {
	tests := []struct {
		name    string
		actions []action
	}{
		{
			name: "case 1: LeetCode 官方示例",
			actions: []action{
				{op: "push", arg: 1},
				{op: "push", arg: 2},
				{op: "peek", wantVal: 1, checkVal: true},
				{op: "pop", wantVal: 1, checkVal: true},
				{op: "empty", wantEmpty: false, checkEmpty: true},
			},
		},
		{
			name: "case 2: 连续 push 后按顺序 pop，验证 FIFO",
			actions: []action{
				{op: "push", arg: 1},
				{op: "push", arg: 2},
				{op: "push", arg: 3},
				{op: "pop", wantVal: 1, checkVal: true},
				{op: "pop", wantVal: 2, checkVal: true},
				{op: "pop", wantVal: 3, checkVal: true},
				{op: "empty", wantEmpty: true, checkEmpty: true},
			},
		},
		{
			name: "case 3: peek 不移除元素，连续 peek 值不变",
			actions: []action{
				{op: "push", arg: 7},
				{op: "peek", wantVal: 7, checkVal: true},
				{op: "peek", wantVal: 7, checkVal: true},
				{op: "pop", wantVal: 7, checkVal: true},
				{op: "empty", wantEmpty: true, checkEmpty: true},
			},
		},
		{
			name: "case 4: 出栈过程中再入队，新元素排在后面",
			actions: []action{
				{op: "push", arg: 1},
				{op: "push", arg: 2},
				{op: "pop", wantVal: 1, checkVal: true}, // 触发倒栈，outStack=[2]
				{op: "push", arg: 3},                    // 进 inStack，不影响 outStack
				{op: "pop", wantVal: 2, checkVal: true},
				{op: "peek", wantVal: 3, checkVal: true}, // outStack 空，再次倒栈
				{op: "pop", wantVal: 3, checkVal: true},
				{op: "empty", wantEmpty: true, checkEmpty: true},
			},
		},
		{
			name: "case 5: 空队列为空",
			actions: []action{
				{op: "empty", wantEmpty: true, checkEmpty: true},
			},
		},
		{
			name: "case 6: push pop 交替，保持顺序",
			actions: []action{
				{op: "push", arg: 1},
				{op: "pop", wantVal: 1, checkVal: true},
				{op: "push", arg: 2},
				{op: "push", arg: 3},
				{op: "pop", wantVal: 2, checkVal: true},
				{op: "push", arg: 4},
				{op: "pop", wantVal: 3, checkVal: true},
				{op: "pop", wantVal: 4, checkVal: true},
				{op: "empty", wantEmpty: true, checkEmpty: true},
			},
		},
		{
			name: "case 7: 负数与重复值",
			actions: []action{
				{op: "push", arg: -5},
				{op: "push", arg: 0},
				{op: "push", arg: -5},
				{op: "pop", wantVal: -5, checkVal: true},
				{op: "peek", wantVal: 0, checkVal: true},
				{op: "pop", wantVal: 0, checkVal: true},
				{op: "pop", wantVal: -5, checkVal: true},
				{op: "empty", wantEmpty: true, checkEmpty: true},
			},
		},
		{
			name:    "case 8: 大量数据验证顺序与容量不丢失",
			actions: buildLargeScript(1000),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runScript(t, tt.actions)
		})
	}
}

// buildLargeScript 构造 n 次 push 再 n 次 pop 的脚本，期望出队顺序为 1..n。
func buildLargeScript(n int) []action {
	actions := make([]action, 0, 2*n+1)
	for i := 1; i <= n; i++ {
		actions = append(actions, action{op: "push", arg: i})
	}
	for i := 1; i <= n; i++ {
		actions = append(actions, action{op: "pop", wantVal: i, checkVal: true})
	}
	actions = append(actions, action{op: "empty", wantEmpty: true, checkEmpty: true})
	return actions
}
