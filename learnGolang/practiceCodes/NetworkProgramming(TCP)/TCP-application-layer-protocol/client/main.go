package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"

	"TCP-application-layer-protocol/protocol"
)

func main() {

	// 1. 连接 TCP 服务端
	conn, err := net.Dial("tcp", "127.0.0.1:8080")
	if err != nil {
		fmt.Println("连接失败:", err)
		return
	}

	defer conn.Close()

	fmt.Println("成功连接 TCP 服务端！")

	reader := bufio.NewReader(os.Stdin)

	for {

		// 2. 读取控制台输入
		fmt.Print("请输入消息:")

		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("读取失败:", err)
			return
		}

		message = strings.TrimSpace(message)

		if message == "exit" {
			fmt.Println("客户端退出")
			return
		}

		// 3. 编码消息
		data, err := protocol.Encode([]byte(message))
		if err != nil {
			fmt.Println("编码失败:", err)
			continue
		}

		// 4. 发送消息
		_, err = conn.Write(data)
		if err != nil {
			fmt.Println("发送失败:", err)
			return
		}

		// 5. 解码服务端响应
		response, err := protocol.Decode(conn)
		if err != nil {
			fmt.Println("接收失败:", err)
			return
		}

		fmt.Println("服务端响应:", string(response))
	}
}
