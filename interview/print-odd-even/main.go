package main

import (
	"fmt"
	"sync"
)

func main() {
	odd := make(chan struct{}, 1)
	even := make(chan struct{}, 1)
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		for i := 1; i <= 20; i += 2 {
			<-odd
			fmt.Printf("奇数:%d\n", i)
			even <- struct{}{}
		}
		wg.Done()
	}()

	go func() {
		for i := 2; i <= 20; i += 2 {
			<-even
			fmt.Printf("偶数:%d\n", i)
			odd <- struct{}{}

		}
		wg.Done()
	}()

	odd <- struct{}{}
	wg.Wait()

}
