package main

import (
	"fmt"
	"sync"
)

func producter(id int, ch chan int, pw *sync.WaitGroup) {
	defer pw.Done()
	for i := 0; i < 3; i++ {
		ch <- id*10 + i
		fmt.Printf("producter:%d, product:%d \n", id, id*10+i)
	}
}

func consumer(id int, ch chan int, cw *sync.WaitGroup) {
	defer cw.Done()
	for v := range ch {
		fmt.Printf("consumer:%d,consume:%d\n", id, v)
	}
}

func main() {
	var cw, pw sync.WaitGroup
	ch := make(chan int, 10)

	for i := 0; i < 3; i++ {
		pw.Add(1)
		go producter(i, ch, &pw)
	}

	for i := 0; i < 2; i++ {
		cw.Add(1)
		go consumer(i, ch, &cw)
	}
	pw.Wait()
	close(ch)
	cw.Wait()
}
