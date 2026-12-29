package main

import (
	"errors"
	"fmt"
	"io"
	"net"

	"Echo-server/protocol"
)

func main() {

	// 1. 创建 TCP 监听器
	listener, err := net.Listen("tcp", ":8080")

	if err != nil {
		fmt.Println("服务端启动失败:", err)
		return
	}

	defer listener.Close()

	fmt.Println("TCP Echo Server 启动成功！")
	fmt.Println("监听地址: :8080")

	// 2. 不断接受客户端连接
	for {

		conn, err := listener.Accept()

		if err != nil {
			fmt.Println("接受连接失败:", err)
			continue
		}

		fmt.Println("客户端连接:", conn.RemoteAddr())

		// 3. 每个客户端使用独立 Goroutine
		go handleConn(conn)
	}
}

// 处理客户端连接
func handleConn(conn net.Conn) {

	defer conn.Close()

	fmt.Println("开始处理客户端:", conn.RemoteAddr())

	for {

		// 4. 解码客户端消息
		message, err := protocol.Decode(conn)

		if err != nil {

			if errors.Is(err, io.EOF) {
				fmt.Println("客户端正常断开:", conn.RemoteAddr())

			} else {
				fmt.Println("读取消息失败:", err)
			}

			return
		}

		fmt.Printf(
			"收到客户端 %s 的消息: %s\n",
			conn.RemoteAddr(),
			string(message),
		)

		// 5. 将消息原样返回
		err = protocol.WriteMessage(conn, message)

		if err != nil {
			fmt.Println("消息发送失败:", err)
			return
		}

		fmt.Println("消息已返回客户端")
	}
}
