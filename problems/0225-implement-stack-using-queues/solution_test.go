package mystack

import "testing"

// action 描述脚本里的一步操作。checkVal / checkEmpty 标记该步是否需要断言。
type action struct {
	op         string // "push" | "pop" | "top" | "empty"
	arg        int
	wantVal    int // pop / top 的期望返回值
	wantEmpty  bool
	checkVal   bool
	checkEmpty bool
}

// runScript 按顺序执行一组操作，校验每一步的返回值。
func runScript(t *testing.T, actions []action) {
	t.Helper()
	s := NewMyStack()

	for i, a := range actions {
		switch a.op {
		case "push":
			s.Push(a.arg)
		case "pop":
			got := s.Pop()
			if a.checkVal && got != a.wantVal {
				t.Errorf("step %d pop = %d, want %d", i, got, a.wantVal)
			}
		case "top":
			got := s.Top()
			if a.checkVal && got != a.wantVal {
				t.Errorf("step %d top = %d, want %d", i, got, a.wantVal)
			}
		case "empty":
			got := s.Empty()
			if a.checkEmpty && got != a.wantEmpty {
				t.Errorf("step %d empty = %v, want %v", i, got, a.wantEmpty)
			}
		default:
			t.Fatalf("step %d unknown op %q", i, a.op)
		}
	}
}

func TestMyStack(t *testing.T) {
	tests := []struct {
		name    string
		actions []action
	}{
		{
			name: "case 1: LeetCode 官方示例",
			actions: []action{
				{op: "push", arg: 1},
				{op: "push", arg: 2},
				{op: "top", wantVal: 2, checkVal: true},
				{op: "pop", wantVal: 2, checkVal: true},
				{op: "empty", wantEmpty: false, checkEmpty: true},
			},
		},
		{
			name: "case 2: 连续 push 后逆序 pop，验证 LIFO",
			actions: []action{
				{op: "push", arg: 1},
				{op: "push", arg: 2},
				{op: "push", arg: 3},
				{op: "pop", wantVal: 3, checkVal: true},
				{op: "pop", wantVal: 2, checkVal: true},
				{op: "pop", wantVal: 1, checkVal: true},
				{op: "empty", wantEmpty: true, checkEmpty: true},
			},
		},
		{
			name: "case 3: top 不移除元素，连续 top 值不变",
			actions: []action{
				{op: "push", arg: 7},
				{op: "top", wantVal: 7, checkVal: true},
				{op: "top", wantVal: 7, checkVal: true},
				{op: "pop", wantVal: 7, checkVal: true},
				{op: "empty", wantEmpty: true, checkEmpty: true},
			},
		},
		{
			name: "case 4: push / pop 交错，保持后进先出",
			actions: []action{
				{op: "push", arg: 1},
				{op: "push", arg: 2},
				{op: "pop", wantVal: 2, checkVal: true},
				{op: "push", arg: 3},
				{op: "top", wantVal: 3, checkVal: true},
				{op: "pop", wantVal: 3, checkVal: true},
				{op: "pop", wantVal: 1, checkVal: true},
				{op: "empty", wantEmpty: true, checkEmpty: true},
			},
		},
		{
			name: "case 5: 空栈为空",
			actions: []action{
				{op: "empty", wantEmpty: true, checkEmpty: true},
			},
		},
		{
			name: "case 6: 单元素反复 push/pop",
			actions: []action{
				{op: "push", arg: 42},
				{op: "top", wantVal: 42, checkVal: true},
				{op: "pop", wantVal: 42, checkVal: true},
				{op: "empty", wantEmpty: true, checkEmpty: true},
				{op: "push", arg: 99},
				{op: "pop", wantVal: 99, checkVal: true},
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
				{op: "top", wantVal: 0, checkVal: true},
				{op: "pop", wantVal: 0, checkVal: true},
				{op: "pop", wantVal: -5, checkVal: true},
				{op: "empty", wantEmpty: true, checkEmpty: true},
			},
		},
		{
			name:    "case 8: 大量数据验证逆序与容量不丢失",
			actions: buildLargeScript(1000),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runScript(t, tt.actions)
		})
	}
}

// buildLargeScript 构造 n 次 push 再 n 次 pop 的脚本，期望出栈顺序为 n..1。
func buildLargeScript(n int) []action {
	actions := make([]action, 0, 2*n+1)
	for i := 1; i <= n; i++ {
		actions = append(actions, action{op: "push", arg: i})
	}
	for i := n; i >= 1; i-- {
		actions = append(actions, action{op: "pop", wantVal: i, checkVal: true})
	}
	actions = append(actions, action{op: "empty", wantEmpty: true, checkEmpty: true})
	return actions
}
