package main

import "fmt"

// func main() {

// 	// 创建 Channel
// 	ch := make(chan int)

// 	// 启动 Goroutine
// 	go func() {
// 		ch <- 100
// 	}()

// 	// 接收数据
// 	num := <-ch

// 	fmt.Println("接收到的数据：", num)
// }

// 无缓冲Channel的阻塞机制
// 情况1：只有发送方，没有接收方
// func main() {

// 	ch := make(chan int)

// 	ch <- 100
// }

// 情况2：只有接收方，没有发送方
// func main() {

// 	ch := make(chan int)

// 	num := <-ch

// 	println(num)
// }

// 情况3：发送方和接收方都存在
// func main() {

// 	ch := make(chan int)

// 	go func() {
// 		ch <- 100
// 	}()

// 	num := <-ch

// 	fmt.Println(num)
// }

// 有缓冲Channel
// 创建
// func main() {

// 	ch := make(chan int, 3)

// 	// 发送数据
// 	ch <- 100
// 	ch <- 200
// 	ch <- 300

// 	fmt.Println("发送完成")
// 	close(ch)

// 	// 接收数据
// 	fmt.Println(<-ch)
// 	fmt.Println(<-ch)
// 	fmt.Println(<-ch)
// }

// 关闭Channel
// func main() {
// 	ch := make(chan int, 2)

// 	ch <- 100
// 	ch <- 200

// 	close(ch)

// 	// for i := 0; i < 3; i++ {

// 	// 	value, ok := <-ch

// 	// 	if !ok {
// 	// 		fmt.Println("Channel 已关闭")
// 	// 		break
// 	// 	}

// 	// 	fmt.Println("接收到：", value)
// 	// }

// 	for value := range ch {
// 		fmt.Println("接收到：", value)
// 	}
// }

// 生产者消费者模型
// func main() {
// 	model.PCservice()
// }

// 练习无缓冲Channel
func main() {
	// ch := make(chan int)

	// // 启动Goroutine发送数据
	// go func() {
	// 	ch <- 100
	// }()

	// // 接收数据
	// num := <-ch
	// fmt.Println("接收到的数据：", num)

	ch := make(chan int, 5)
	for i := 0; i < 5; i++ {
		ch <- i
		fmt.Println("发送数据：", i)
	}
	close(ch)
	// 接收数据
	for value := range ch {
		fmt.Println("接收到数据：", value)
	}
}
