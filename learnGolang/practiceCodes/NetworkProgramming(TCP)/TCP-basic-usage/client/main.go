package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {

	// 1. 连接 TCP 服务端
	// Dial 方法会阻塞，直到连接成功或失败
	// 本地回环地址 127.0.0.1 连接到本机的 8080 端口
	conn, err := net.Dial("tcp", "127.0.0.1:8080")

	// 输出connect的类型
	fmt.Printf("conn的类型: %T\n", conn)
	fmt.Printf("conn的内容: %v\n", conn)

	var _ net.Conn
	if err != nil {
		fmt.Println("连接失败:", err)
		return
	}

	// 2. 确保在函数退出时关闭连接
	defer conn.Close()

	fmt.Println("成功连接 TCP 服务端！")

	// 创建一个服务端连接读取器
	// 为什么要把 bufio.NewReader(conn) 放在循环外面？
	// 因为 bufio.Reader 有缓冲区。
	// 如果每次循环都重新创建 Reader，可能会丢失之前已经读取到缓冲区、但尚未消费的数据。
	// 所以应该复用同一个 Reader。
	serverReader := bufio.NewReader(conn)

	// 先接收服务端欢迎消息
	welcome, err := serverReader.ReadString('\n')
	if err != nil {
		fmt.Println("接收欢迎消息失败:", err)
		return
	}

	fmt.Println("服务端欢迎:", welcome)

	// 3. 创建一个 bufio.Reader 来读取控制台输入
	reader := bufio.NewReader(os.Stdin)

	for {

		// 4. 从控制台读取用户输入
		fmt.Print("请输入消息:")

		// ReadString 方法会阻塞，直到用户输入一行文本并按下回车键
		message, err := reader.ReadString('\n')

		if err != nil {
			fmt.Println("读取失败:", err)
			return
		}

		// 5. 发送消息
		// Write 方法会阻塞，直到消息发送成功或失败
		// Write 方法返回发送的字节数和错误信息
		// []byte(message) 将字符串转换为字节切片
		_, err = conn.Write([]byte(message))

		if err != nil {
			fmt.Println("发送失败:", err)
			return
		}

		// 6. 接收服务端响应
		// ReadString 方法会阻塞，直到接收到一行文本或发生错误
		// bufio.NewReader(conn) 创建一个 bufio.Reader 来读取连接上的数据
		// response, err := bufio.NewReader(conn).ReadString('\n')
		response, err := serverReader.ReadString('\n')

		if err != nil {
			fmt.Println("接收失败:", err)
			return
		}

		fmt.Println("服务端响应:", response)

		// 如果输入 exit，则退出客户端
		if strings.TrimSpace(message) == "exit" {
			fmt.Println("客户端退出")
			return
		}
	}
}
