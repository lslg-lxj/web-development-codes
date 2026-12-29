package main

import (
	"fmt"
	"os"
)

func main() {

	// 创建一个字节切片，包含要写入的数据
	data := []byte("Hello Go Writer!")

	// Write方法将数据写入到标准输出（os.Stdout），返回写入的字节数和错误信息
	// os.Stdout是一个实现了io.Writer接口的对象，表示标准输出流。
	fmt.Printf("os.Stdout的类型: %T\n", os.Stdout)

	// 把date写入到标准输出os.Stdout(*os.File类型)中
	n, err := os.Stdout.Write(data)

	if err != nil {
		fmt.Println("写入失败:", err)
		return
	}

	fmt.Println()
	fmt.Println("写入字节数:", n)
}
