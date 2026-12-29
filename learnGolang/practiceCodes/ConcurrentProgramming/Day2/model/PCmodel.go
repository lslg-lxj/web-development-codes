package model

import (
	"fmt"
	"time"
)

// 生产者
func producer(ch chan int) {

	for i := 1; i <= 5; i++ {

		fmt.Println("生产任务：", i)

		ch <- i

	}

	close(ch)

}

// 消费者
func consumer(ch chan int, name string) {

	for task := range ch {

		fmt.Println(name, "正在处理任务：", task)

		time.Sleep(time.Second)

	}

	fmt.Println(name, "处理完成")

}

func PCservice() {
	// 创建有缓冲 Channel
	ch := make(chan int, 3)

	// 启动生产者
	go producer(ch)

	// 启动两个消费者
	go consumer(ch, "消费者 A")

	go consumer(ch, "消费者 B")

	time.Sleep(6 * time.Second)

	fmt.Println("主程序结束")
}
