package main

import (
	"fmt"
	"strings"
)

func main() {

	// 创建一个字符串读取器
	// strings.NewReader()函数返回一个*strings.Reader类型的对象
	// *strings.Reader实现了io.Reader接口，可以用来读取字符串数据。
	reader := strings.NewReader("Hello Go")
	// 查看reader的类型
	fmt.Printf("reader的类型: %T\n", reader)
	fmt.Printf("reader的内容: %s\n", reader)

	// 创建4字节的缓冲区
	buffer := make([]byte, 4)

	for {
		// Read方法从reader中读取数据到缓冲区buffer中，返回读取的字节数和错误信息
		n, err := reader.Read(buffer)

		if n > 0 {
			fmt.Printf("读取到的数据: %s\n", buffer[:n])
		}
		// 如果读取到的字节数为0，表示已经读取完毕
		if err != nil {
			fmt.Println("读取结束:", err)
			break
		}
	}
}
