package main

import (
	"fmt"
	"sync"
)

// 为什么需要WaitGroup？
// func worker(id int) {
// 	fmt.Println("任务", id, "开始执行")

// 	// 模拟异步任务
// 	time.Sleep(time.Second)

// 	fmt.Println("任务", id, "执行完成")
// }

// func main() {
// 	for i := 1; i <= 5; i++ {
// 		go worker(i)
// 	}

// 	fmt.Println("main 函数结束")
// }

// 为什么需要mutex？
// var count int

// func worker() {
// 	count++
// 	fmt.Println("当前计数:", count)
// }

// func main() {
// 	for i := 0; i < 1000; i++ {
// 		go worker()
// 	}
// 	fmt.Println("count:", count)
// 	fmt.Println("main 函数结束")
// }

// sync.WaitGroup的使用
// func worker(id int, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	fmt.Println("任务", id, "开始执行")

// 	time.Sleep(time.Second)

// 	fmt.Println("任务", id, "执行完成")
// }

// func main() {
// 	// 创建WaitGroup对象
// 	var wg sync.WaitGroup

// 	for i := 1; i <= 3; i++ {

// 		wg.Add(1)

// 		go worker(i, &wg)
// 	}

// 	wg.Wait()

// 	fmt.Println("所有任务执行完成")
// }

// 使用mutex来保护共享资源
// var count int

// var mu sync.Mutex

// func add(wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	for i := 0; i < 1000; i++ {

// 		mu.Lock()

// 		count++

// 		mu.Unlock()
// 	}
// }

// func main() {
// 	var wg sync.WaitGroup

// 	for i := 0; i < 10; i++ {
// 		wg.Add(1)

// 		go add(&wg)
// 	}

// 	wg.Wait()

// 	fmt.Println("最终结果：", count)
// }

// 用户信息缓存
// type User struct {
// 	Name string
// 	Age  int
// }

// // 一次性批量声明多个变量
// // 声明一个用户map，同时配套一个读写锁，用来在并发环境安全地操作这个map
// var (
// 	users = make(map[int]User)
// 	rw    sync.RWMutex
// )

// func getUser(id int) {
// 	rw.RLock()
// 	defer rw.RUnlock()

// 	user, ok := users[id]

// 	if !ok {
// 		fmt.Println("用户不存在")
// 		return
// 	}

// 	fmt.Println("查询用户：", user)
// }

// func updateUser(id int, user User) {
// 	rw.Lock()
// 	defer rw.Unlock()

// 	users[id] = user

// 	fmt.Println("用户更新成功")
// }

// func main() {
// 	users[1] = User{
// 		Name: "Tom",
// 		Age:  20,
// 	}

// 	var wg sync.WaitGroup

// 	// 启动 5 个读任务
// 	for i := 0; i < 5; i++ {
// 		wg.Add(1)

// 		go func() {
// 			defer wg.Done()

// 			getUser(1)
// 		}()
// 	}

// 	// 启动 1 个写任务
// 	wg.Add(1)

// 	go func() {
// 		defer wg.Done()

// 		updateUser(1, User{
// 			Name: "Tom",
// 			Age:  21,
// 		})
// 	}()

// 	wg.Wait()

// 	fmt.Println("所有任务完成")
// }

// 数据竞争检测
// Race Detector 是 Go 语言自带的一个工具，用于检测程序中可能存在的数据竞争问题。
// 数据竞争是指多个 goroutine 同时访问同一共享变量，并且至少有一个 goroutine 对该变量进行了写操作，而没有使用适当的同步机制（如互斥锁）来保护访问。
// 使用 Race Detector 可以帮助开发者在开发阶段发现潜在的并发问题，从而提高程序的稳定性和可靠性。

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

	fmt.Println("count:", count)
}

// 计数器
// func main() {
// 	// counter := &Counter{}
// 	counterServicce := service.NewCountService()

// 	var wg sync.WaitGroup

// 	// 启动 10 个 Goroutine
// 	for i := 0; i < 10; i++ {
// 		wg.Add(1)

// 		go func() {
// 			defer wg.Done()

// 			for j := 0; j < 1000; j++ {
// 				counterServicce.Increment()
// 			}
// 		}()
// 	}
// 	wg.Wait()
// 	fmt.Println("最终结果：", counterServicce.Value())

// 	// 重置
// 	counterServicce.Reset()
// 	fmt.Println("重置后结果：", counterServicce.Value())
// }
