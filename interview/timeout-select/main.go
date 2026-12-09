package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ============ select + context 实现超时控制 ============

// doWithTimeout 用 select 三选一：正常返回 / context 取消 / time.After 兜底超时
func doWithTimeout(ctx context.Context, ch <-chan int) (int, error) {
	select {
	case v := <-ch:
		return v, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	case <-time.After(3 * time.Second):
		return 0, errors.New("timeout")
	}
}

// ============ 易错对比：time.After 在循环里会泄漏 ============

// doLoopBad 错误示范：每次循环都调 time.After，每次都新建 timer 没人 Stop
func doLoopBad(ch <-chan int, count int) {
	for i := 0; i < count; i++ {
		select {
		case v := <-ch:
			fmt.Printf("收到 %d\n", v)
		case <-time.After(1 * time.Second): // ❌ 泄漏：每次新建 timer，不会被回收
			fmt.Println("超时")
		}
	}
}

// doLoopGood 正确示范：time.NewTimer + Stop
func doLoopGood(ch <-chan int, count int) {
	for i := 0; i < count; i++ {
		timer := time.NewTimer(1 * time.Second) // ✅ 手动创建
		select {
		case v := <-ch:
			fmt.Printf("收到 %d\n", v)
		case <-timer.C:
			fmt.Println("超时")
		}
		timer.Stop() // ✅ 必须 Stop，释放 timer 资源
	}
}

// ============ 配套：模拟慢数据源 ============

func slowSource(delay time.Duration) <-chan int {
	ch := make(chan int)
	go func() {
		time.Sleep(delay)
		ch <- 42
	}()
	return ch
}

// ============ 测试 ============

func main() {
	fmt.Println("===== 场景 1：正常返回（数据源 500ms，超时 3s）=====")
	ch1 := slowSource(500 * time.Millisecond)
	ctx1, _ := context.WithTimeout(context.Background(), 3*time.Second)
	v, err := doWithTimeout(ctx1, ch1)
	fmt.Printf("结果: v=%d, err=%v\n\n", v, err)

	fmt.Println("===== 场景 2：time.After 兜底超时（数据源 5s，兜底 3s）=====")
	ch2 := slowSource(5 * time.Second)
	ctx2, _ := context.WithTimeout(context.Background(), 10*time.Second) // context 不会先触发
	v, err = doWithTimeout(ctx2, ch2)
	fmt.Printf("结果: v=%d, err=%v\n\n", v, err)

	fmt.Println("===== 场景 3：context 主动取消 =====")
	ch3 := slowSource(5 * time.Second)
	ctx3, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(500 * time.Millisecond)
		cancel() // 主动取消
	}()
	v, err = doWithTimeout(ctx3, ch3)
	fmt.Printf("结果: v=%d, err=%v\n\n", v, err)

	fmt.Println("===== 场景 4：生产推荐 —— context.WithTimeout =====")
	ch4 := slowSource(5 * time.Second)
	ctx4, cancel4 := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel4()
	select {
	case v := <-ch4:
		fmt.Printf("结果: v=%d\n", v)
	case <-ctx4.Done():
		fmt.Printf("结果: err=%v\n", ctx4.Err())
	}
}
