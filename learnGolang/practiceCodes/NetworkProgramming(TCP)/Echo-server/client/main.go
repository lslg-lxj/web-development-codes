package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"

	"Echo-server/protocol"
)

func main() {

	// 1. 连接服务端
	conn, err := net.Dial("tcp", "127.0.0.1:8080")

	if err != nil {
		fmt.Println("连接失败:", err)
		return
	}

	defer conn.Close()

	fmt.Println("成功连接 TCP Echo Server！")

	// 2. 创建控制台读取器
	reader := bufio.NewReader(os.Stdin)

	for {

		fmt.Print("请输入消息:")

		// 3. 读取用户输入
		message, err := reader.ReadString('\n')

		if err != nil {
			fmt.Println("读取输入失败:", err)
			return
		}

		// 只删除末尾的换行符，保留用户输入的其他空格
		message = strings.TrimRight(message, "\r\n")

		// 4. 判断退出命令
		if message == "exit" {
			fmt.Println("客户端退出")
			return
		}

		// 5. 编码并发送消息
		err = protocol.WriteMessage(conn, []byte(message))

		if err != nil {
			fmt.Println("发送消息失败:", err)
			return
		}

		// 6. 接收服务端响应
		response, err := protocol.Decode(conn)

		if err != nil {
			fmt.Println("接收响应失败:", err)
			return
		}

		fmt.Println("服务端响应:", string(response))
	}
}
