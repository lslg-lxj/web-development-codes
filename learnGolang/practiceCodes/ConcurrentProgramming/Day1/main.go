package main

import (
	"fmt"
	"sync"
)

// 串行任务
// func task(name string) {
// 	fmt.Println(name, "开始执行")

// 	time.Sleep(time.Second)

// 	fmt.Println(name, "执行结束")
// }

// func main() {
// 	task("任务 A")
// 	task("任务 B")
// 	task("任务 C")
// }

// func printNumber() {
// 	for i := 1; i <= 5; i++ {
// 		fmt.Println(i)
// 		time.Sleep(time.Second)
// 	}
// }

// func main() {
// 	printNumber()

// 	fmt.Println("main 函数结束")
// }

// 使用goroutine实现并发任务
// func printNumber() {
// 	for i := 1; i <= 5; i++ {
// 		fmt.Println(i)
// 		time.Sleep(time.Second)
// 	}
// }

// func main() {
// 	go printNumber()

// 	fmt.Println("main 函数结束")

// 	// time.Sleep(6 * time.Second)
// }

// 启动多个Goroutine
// func printTask(name string) {
// 	for i := 1; i <= 3; i++ {
// 		fmt.Println(name, i)

// 		time.Sleep(time.Second)
// 	}
// }

// func main() {
// 	go printTask("任务 A")

// 	go printTask("任务 B")

// 	go printTask("任务 C")

// 	time.Sleep(5 * time.Second)
// }

// 测试Goroutine的调度
// func main() {

// 	// 查看当前 Go 版本
// 	fmt.Println("Go Version:", runtime.Version())

// 	// 查看逻辑 CPU 核心数量
// 	fmt.Println("CPU 数量:", runtime.NumCPU())

// 	// 查看当前 GOMAXPROCS
// 	fmt.Println("GOMAXPROCS:", runtime.GOMAXPROCS(0))

// 	// 查看当前 Goroutine 数量
// 	fmt.Println("Goroutine 数量:", runtime.NumGoroutine())
// }

// func task() {
// 	time.Sleep(3 * time.Second)
// }

// func main() {

// 	fmt.Println("初始 Goroutine 数量:",
// 		runtime.NumGoroutine())

// 	for i := 0; i < 5; i++ {
// 		go task()
// 	}

// 	fmt.Println("启动后 Goroutine 数量:",
// 		runtime.NumGoroutine())

// 	time.Sleep(4 * time.Second)

// 	fmt.Println("结束后 Goroutine 数量:",
// 		runtime.NumGoroutine())
// }

// func worker(task string) {
// 	for i := 1; i <= 3; i++ {
// 		fmt.Println(task, i)
// 		time.Sleep(time.Second)
// 	}
// }

// func main() {
// 	go worker("任务 A")
// 	go worker("任务 B")
// 	go worker("任务 C")

// 	time.Sleep(4 * time.Second)

// 	fmt.Println("Goroutine 数量:", runtime.NumGoroutine())
// 	fmt.Println("main 函数结束")
// }

func main() {
	var wg sync.WaitGroup
	for i := 1; i <= 10; i++ {
		// 把 i 传进去，防止闭包捕获同一个循环变量
		num := i
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			fmt.Printf("Goroutine %d 正在执行\n", n)
		}(num)
	}
	wg.Wait()
	fmt.Println("main 函数结束")
}
