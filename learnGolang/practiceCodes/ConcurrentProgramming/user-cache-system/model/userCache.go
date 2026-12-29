package model

import (
	"sync"
)

type UserCache struct {
	cache sync.Map // 使用 sync.Map 来实现并发安全的缓存
}

// AddUser 添加用户到缓存
func (uc *UserCache) AddUser(user User) {
	uc.cache.Store(user.ID, user)
}

// GetUser 查询用户
func (uc *UserCache) GetUser(id int) (User, bool) {
	if user, ok := uc.cache.Load(id); ok {
		return user.(User), true
	}
	return User{}, false
}

// DeleteUser 删除用户
func (uc *UserCache) DeleteUser(id int) {
	uc.cache.Delete(id)
}

// 遍历用户
func (uc *UserCache) RangeUsers(f func(User)) {
	uc.cache.Range(func(key, value interface{}) bool {
		f(value.(User))
		return true
	})
}
