// package main

// import "fmt"

// func main() {
// 	// 输出hello world
// 	// fmt.Println("Hello Go!")

// 	var age int
// 	var name string
// 	var isLogin bool

// 	fmt.Println(age)
// 	fmt.Println(name)
// 	fmt.Println(isLogin)
// }

package main

import (
	"fmt"
	"net/http"
)

func main() {

	// 注册路由
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// / 在 Go 默认路由器中是一个兜底匹配规则
		// 如果请求的路径不是 /，则返回 404
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		// 返回响应内容
		fmt.Fprintln(w, "Hello Go Server!")

	})

	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		// 限制路由请求方法
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		fmt.Fprintln(w, "hello world")
	})

	http.HandleFunc("/info", func(w http.ResponseWriter, r *http.Request) {
		name := "张三"
		age := 18
		major := "计算机科学与技术"
		fmt.Fprintf(w, "姓名: %s, 年龄: %d, 专业: %s", name, age, major)
	})
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK")
	})

	// 启动 HTTP 服务
	fmt.Println("Server running at http://localhost:8080")

	err := http.ListenAndServe("127.0.0.1:8080", nil)

	if err != nil {
		fmt.Println("Server start failed:", err)
	}
}
