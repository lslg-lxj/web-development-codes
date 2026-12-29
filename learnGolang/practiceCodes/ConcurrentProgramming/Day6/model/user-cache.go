package main

import (
	"fmt"
	"sync"
)

type User struct {
	ID   int
	Name string
	Age  int
}

type UserCache struct {
	mu    sync.RWMutex
	users map[int]User
}

func NewUserCache() *UserCache {
	return &UserCache{
		users: make(map[int]User),
	}
}

// 添加用户
func (c *UserCache) Add(user User) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.users[user.ID] = user
}

// 查询用户
func (c *UserCache) Get(id int) (User, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	user, ok := c.users[id]

	return user, ok
}

// 删除用户
func (c *UserCache) Delete(id int) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.users, id)
}

// 打印用户数量
func (c *UserCache) Count() int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return len(c.users)
}

func main() {
	cache := NewUserCache()

	// cache.Add(User{
	// 	ID:   1,
	// 	Name: "Tom",
	// 	Age:  20,
	// })

	// user, ok := cache.Get(1)

	// if ok {
	// 	fmt.Println("查询成功：", user)
	// }

	// fmt.Println("用户数量：", cache.Count())

	// 并发测试
	var wg sync.WaitGroup

	// 并发添加用户
	for i := 1; i <= 100; i++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			cache.Add(User{
				ID:   id,
				Name: fmt.Sprintf("User%d", id),
				Age:  20 + id,
			})
		}(i)
	}

	// 并发查询用户
	for i := 1; i <= 100; i++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			user, ok := cache.Get(id)

			if ok {
				fmt.Println(user.Name)
			}
		}(i)
	}

	wg.Wait()

	fmt.Println("最终用户数量：", cache.Count())
}
