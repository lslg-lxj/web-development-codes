package protocol

import (
	"encoding/binary"
	"fmt"
	"io"
)

// HeaderSize 定义了消息头的大小（4字节）
const HeaderSize = 4

// MaxMessageSize 定义了消息的最大长度（1MB）
const MaxMessageSize = 1024 * 1024 // 1MB

// Encode 将消息编码为长度前缀格式
func Encode(message []byte) ([]byte, error) {

	// 1. 检查消息长度
	// message存放在字节切片中，len(message)表示消息的长度，单位是字节
	if len(message) > MaxMessageSize {
		return nil, fmt.Errorf("消息过长")
	}

	// 2. 创建完整消息缓冲区
	// make(切片类型, 长度) 创建一个指定长度的切片，切片的类型是字节切片([]byte)
	data := make([]byte, HeaderSize+len(message))

	// 3. 将消息长度写入前4个字节
	// data[:HeaderSize]表示切片data的前4个字节
	// binary.BigEndian.PutUint32 将一个32位的无符号整数以大端序写入到字节切片中
	binary.BigEndian.PutUint32(
		data[:HeaderSize],
		uint32(len(message)),
	)

	// 4. 将消息内容写入后面的区域
	// copy(dst, src) 将源切片(src)的内容复制到目标切片(dst)中
	copy(data[HeaderSize:], message)

	// data是一个字节切片，底层是一个数组，存放了消息的长度和内容
	// 为什么局部变量data可以返回？
	// 因为Go语言的切片是引用类型，返回切片时实际上是返回了底层数组的引用，而不是整个数组的拷贝，所以不会导致内存泄漏或数据丢失。
	return data, nil
}

// Decode 从 TCP 连接中读取一条完整消息
func Decode(reader io.Reader) ([]byte, error) {

	// 1. 读取4字节消息头
	header := make([]byte, HeaderSize)

	_, err := io.ReadFull(reader, header)
	if err != nil {
		return nil, err
	}

	// 2. 解析消息长度
	length := binary.BigEndian.Uint32(header)

	// 3. 检查消息长度是否合法
	if length > MaxMessageSize {
		return nil, fmt.Errorf("消息长度超过限制")
	}

	// 4. 根据长度创建消息缓冲区
	message := make([]byte, int(length))

	// 5. 完整读取消息内容
	_, err = io.ReadFull(reader, message)
	if err != nil {
		return nil, err
	}

	return message, nil
}
