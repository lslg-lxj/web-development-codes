package main

import (
	"fmt"
	"time"
)

// select基本使用
// func main() {
// 	userCh := make(chan string)
// 	orderCh := make(chan string)

// 	// 模拟异步操作:需要3秒获取用户信息
// 	go func() {
// 		time.Sleep(3 * time.Second)
// 		userCh <- "用户信息"
// 	}()

// 	// 模拟异步操作:需要1秒获取订单信息
// 	go func() {
// 		time.Sleep(time.Second)
// 		orderCh <- "订单信息"
// 	}()

// 	select {
// 	case user := <-userCh:
// 		fmt.Println(user)

// 	case order := <-orderCh:
// 		fmt.Println(order)
// 	}
// }

// 超时控制
// func main() {
// 	fmt.Println("开始等待")

// 	ch := time.After(3 * time.Second)

// 	t := <-ch

// 	fmt.Println("时间到达：", t)
// }

// for+select实现多次监听
// func main() {
// 	// 创建一个数据通道和一个退出信号通道
// 	dataCh := make(chan int)
// 	// struct{}空结构体，不占内存
// 	// 这种通道常用来做信号通道，只关心有没有信号，不关心内容。
// 	done := make(chan struct{})

// 	// 子协程
// 	// 循环发送 1、2、3、4、5，每发一个休眠 500 ms，模拟间隔生产数据；
// 	// 5 个数字全部发送完毕之后，执行 close(done)；
// 	// 关闭通道之后，`<-done` 这个接收操作会立刻返回，不会阻塞。
// 	go func() {
// 		for i := 1; i <= 5; i++ {
// 			dataCh <- i
// 			time.Sleep(500 * time.Millisecond)
// 		}

// 		// 关闭done通道，通知主协程退出
// 		close(done)
// 	}()

// 	// 主协程
// 	for {
// 		select {
// 		case value := <-dataCh:
// 			fmt.Println("接收数据：", value)

// 		case <-done:
// 			fmt.Println("收到退出信号")
// 			return
// 		}
// 	}
// }

// 模拟一个后端服务同时查询多个数据源的场景

type Result struct {
	Name string
	Data string
}

// 模拟数据查询
func query(
	name string,
	duration time.Duration,
	ch chan<- Result,
) {
	time.Sleep(duration)

	ch <- Result{
		Name: name,
		Data: name + "查询成功",
	}
}

func main() {
	start := time.Now()

	// 三个任务，每个任务发送一次结果
	resultCh := make(chan Result, 3)

	// 保存已经获取的结果
	results := make(map[string]string)

	// 并发执行查询任务
	go query(
		"用户信息",
		time.Second,
		resultCh,
	)

	go query(
		"订单信息",
		2*time.Second,
		resultCh,
	)

	go query(
		"权限信息",
		5*time.Second,
		resultCh,
	)

	// 设置整个任务的超时时间
	timer := time.NewTimer(3 * time.Second)

	defer timer.Stop()

Loop:
	for len(results) < 3 {
		select {
		case result := <-resultCh:
			results[result.Name] = result.Data

			fmt.Println("收到结果：", result.Data)

		case <-timer.C:
			fmt.Println("查询超时，停止等待")
			break Loop
		}
	}

	fmt.Println("最终查询结果：", results)

	fmt.Println("已完成任务数：", len(results))

	fmt.Println("总耗时：", time.Since(start))
}
