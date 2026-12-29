package main

import (
	"fmt"
	"net"

	"TCP-application-layer-protocol/protocol"
)

func main() {

	// 1. 创建 TCP 监听器
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("监听失败:", err)
		return
	}

	// 延迟关闭监听器
	defer listener.Close()

	fmt.Println("TCP 服务端启动成功，监听8080端口")

	for {

		// 2. 接受客户端连接
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("连接失败:", err)
			continue
		}

		fmt.Println("客户端连接:", conn.RemoteAddr())

		// 3. 并发处理连接
		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {

	defer conn.Close()

	for {

		// 4. 解码一条完整消息
		message, err := protocol.Decode(conn)

		if err != nil {

			if err.Error() == "EOF" {
				fmt.Println("客户端正常断开")
			} else {
				fmt.Println("读取消息失败:", err)
			}

			return
		}

		fmt.Println("收到客户端消息:", string(message))

		// 5. 将消息重新编码
		response, err := protocol.Encode(
			[]byte("服务端收到: " + string(message)),
		)

		if err != nil {
			fmt.Println("编码失败:", err)
			return
		}

		// 6. 发送响应
		_, err = conn.Write(response)

		if err != nil {
			fmt.Println("发送失败:", err)
			return
		}
	}
}
