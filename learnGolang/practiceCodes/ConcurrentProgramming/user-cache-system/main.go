package main

import (
	"fmt"
	"sync"
	"user-cache-system/model"
)

// 实现一个用户缓存系统。支持：
// - 添加用户。
// - 查询用户。
// - 删除用户。
// - 并发添加多个用户。
// - 并发查询多个用户。
// - 保证数据安全。
// - 遍历用户。

func main() {
	var userCache model.UserCache

	// 示例：添加用户
	userCache.AddUser(model.User{ID: 1, Name: "Alice", Age: 25})
	userCache.AddUser(model.User{ID: 2, Name: "Bob", Age: 30})

	// 示例：查询用户
	user, ok := userCache.GetUser(1)
	if ok {
		fmt.Printf("User found: %+v\n", user)
	} else {
		fmt.Println("User not found")
	}

	// 示例：删除用户
	userCache.DeleteUser(1)

	// 示例：并发操作
	var wg sync.WaitGroup
	for i := 3; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			userCache.AddUser(model.User{ID: id, Name: fmt.Sprintf("User%d", id), Age: id * 5})
		}(i)
	}
	wg.Wait()
}
