package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

func main() {

	// 1. 创建 TCP 监听器
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("监听失败:", err)
		return
	}

	// 确保在函数退出时关闭监听器
	defer listener.Close()

	fmt.Println("TCP 服务端启动成功，监听端口 8080...")

	// 2. 等待客户端连接
	for {
		// Accept 方法会阻塞，直到有客户端连接进来
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("接受连接失败:", err)
			continue
		}

		fmt.Println("客户端已连接:", conn.RemoteAddr())

		// 3. 为每个客户端创建一个 Goroutine
		// 这样可以同时处理多个客户端连接
		go handleConn(conn)
	}
}

// 处理客户端连接
func handleConn(conn net.Conn) {
	// 确保在函数退出时关闭连接
	defer conn.Close()

	// 读取客户端消息之前发送一条欢迎消息
	_, err := conn.Write([]byte("欢迎连接 TCP 服务端！\n"))
	if err != nil {
		fmt.Println("发送欢迎消息失败:", err)
		return
	}

	// 创建一个 bufio.Reader 来读取客户端发送的数据
	reader := bufio.NewReader(conn)

	for {

		// 4. 读取客户端发送的数据
		message, err := reader.ReadString('\n')

		if err != nil {
			fmt.Println("客户端断开连接:", err)
			return
		}

		// 如果客户端输入了 "exit"，则关闭连接
		if strings.TrimSpace(message) == "exit" {
			fmt.Println("客户端请求断开连接")

			conn.Write([]byte("连接即将关闭，再见！\n"))
			return
		}

		fmt.Println("收到客户端消息:", message)

		// 5. 回复客户端
		response := "服务端已收到: " + strings.TrimSpace(message) + "\n"

		_, err = conn.Write([]byte(response))
		if err != nil {
			fmt.Println("发送失败:", err)
			return
		}
	}
}
