package main

import (
	"io"
)

// I/O核心接口：io.Reader/io.Writer
type Reader interface {
    Read(p []byte) (n int, err error)
}
type Writer interface {
    Write(p []byte) (n int, err error)
}


func main() {

}
