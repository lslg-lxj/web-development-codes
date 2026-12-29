package main

import (
	"fmt"
	"sync"
)

var count int

func add(wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 0; i < 1000; i++ {
		count++
	}
}

func main() {
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)

		go add(&wg)
	}

	wg.Wait()

	fmt.Println("最终结果：", count)
}
