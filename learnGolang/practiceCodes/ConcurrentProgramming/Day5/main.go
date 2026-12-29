package main

import (
	"fmt"
	"sync"
)

// func main() {

// 	var once sync.Once

// 	for i := 0; i < 5; i++ {

// 		once.Do(func() {
// 			fmt.Println("初始化操作")
// 		})

// 	}
// }

// 多个Goroutine同时调用once.Do()，只有第一次调用会执行初始化操作，后续的调用都会被忽略。
// 这种机制确保了初始化操作只会执行一次，避免了重复初始化的问题。

// func main() {

// 	var once sync.Once

// 	var wg sync.WaitGroup

// 	for i := 1; i <= 10; i++ {

// 		wg.Add(1)

// 		go func(id int) {

// 			defer wg.Done()

// 			once.Do(func() {
// 				fmt.Println("Goroutine", id, "执行初始化")
// 			})

// 		}(i)

// 	}

// 	wg.Wait()

// 	fmt.Println("所有任务完成")
// }

// sync.Once并发安全测试
// type Config struct {
// 	AppName string
// 	Port    int
// }

// var (
// 	instance *Config
// 	once     sync.Once
// )

// func GetConfig() *Config {

// 	once.Do(func() {

// 		fmt.Println("初始化 Config")

// 		instance = &Config{
// 			AppName: "GoServer",
// 			Port:    8080,
// 		}

// 	})

// 	return instance
// }

// func main() {

// 	var wg sync.WaitGroup

// 	for i := 0; i < 100; i++ {

// 		wg.Add(1)

// 		go func() {

// 			defer wg.Done()

// 			config := GetConfig()

// 			fmt.Println(config.AppName)

// 		}()

// 	}

// 	wg.Wait()

// }

// 数据竞争检测
// var count int

// func add(wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	for i := 0; i < 1000; i++ {
// 		count++
// 	}
// }

// func main() {
// 	var wg sync.WaitGroup

// 	for i := 0; i < 10; i++ {
// 		wg.Add(1)

// 		go add(&wg)
// 	}

// 	wg.Wait()

// 	fmt.Println("count:", count)
// }

// 普通map不是并发安全的，多个Goroutine同时读写map可能会导致数据竞争和程序崩溃。
// func main() {

// 	users := make(map[int]string)

// 	var wg sync.WaitGroup

// 	for i := 0; i < 10; i++ {

// 		wg.Add(1)

// 		go func(id int) {

// 			defer wg.Done()

// 			users[id] = fmt.Sprintf("User%d", id)

// 		}(i)

// 	}

// 	wg.Wait()

// }

// sync.Map是Go语言提供的一个并发安全的map实现，它内部使用了锁机制来保证在多个Goroutine同时访问时不会发生数据竞争。
// sync.Map提供了一些方法来进行并发安全的读写操作，例如Store、Load、Delete等。它适用于需要频繁读写的场景，尤其是在高并发环境下。
func main() {

	var users sync.Map

	actual, loaded := users.LoadOrStore(1, "Tom")

	fmt.Println(actual, loaded)

	actual, loaded = users.LoadOrStore(1, "Jerry")

	fmt.Println(actual, loaded)

}
