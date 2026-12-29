package protocol

import (
	"encoding/binary"
	"fmt"
	"io"
)

// HeaderSize 定义了消息头的大小（4字节）
// MaxMessageSize 定义了消息的最大长度（1MB）
const (
	HeaderSize     = 4
	MaxMessageSize = 1024 * 1024 // 1MB
)

// Encode：将消息编码为长度前缀格式
func Encode(message []byte) ([]byte, error) {

	// 1. 检查消息长度
	if len(message) > MaxMessageSize {
		return nil, fmt.Errorf("message too large")
	}

	// 2. 创建完整消息缓冲区
	data := make([]byte, HeaderSize+len(message))

	// 3. 写入消息长度
	binary.BigEndian.PutUint32(
		data[:HeaderSize],
		uint32(len(message)),
	)

	// 4. 写入消息内容
	copy(data[HeaderSize:], message)

	return data, nil
}

// WriteMessage：将完整消息写入 Writer
// WriteMessage 函数用于将完整的消息写入到指定的 io.Writer 中。
// 它首先调用 Encode 函数对消息进行编码，然后循环写入数据，确保所有数据都被成功写入。
func WriteMessage(w io.Writer, message []byte) error {

	// 1. 编码消息
	data, err := Encode(message)
	if err != nil {
		return err
	}

	// 2. 循环写入，确保所有数据都被写入
	for len(data) > 0 {

		n, err := w.Write(data)

		if err != nil {
			return err
		}

		if n == 0 {
			return io.ErrShortWrite
		}

		data = data[n:]
	}

	return nil
}

// Decode：从 Reader 中读取一条完整消息
func Decode(r io.Reader) ([]byte, error) {

	// 1. 读取消息头
	header := make([]byte, HeaderSize)

	_, err := io.ReadFull(r, header)
	if err != nil {
		return nil, err
	}

	// 2. 解析消息长度
	length := binary.BigEndian.Uint32(header)

	// 3. 检查消息长度
	if length > MaxMessageSize {
		return nil, fmt.Errorf("message too large: %d", length)
	}

	// 4. 创建消息缓冲区
	message := make([]byte, int(length))

	// 5. 完整读取消息体
	_, err = io.ReadFull(r, message)
	if err != nil {
		return nil, err
	}

	return message, nil
}
