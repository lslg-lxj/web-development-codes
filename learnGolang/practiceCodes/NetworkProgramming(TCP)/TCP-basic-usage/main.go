package main

import (
	"fmt"
	"net"
)

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:8080")
	// 输出connect的类型
	fmt.Printf("conn的类型: %T\n", conn)
	fmt.Printf("conn的内容: %v\n", conn)

	if err != nil {
		panic(err)
	} else {
		defer conn.Close()
	}
}
