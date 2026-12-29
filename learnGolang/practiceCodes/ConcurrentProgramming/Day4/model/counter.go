package model

import "sync"

// Counter 是一个计数器
// 支持并发安全
type Counter struct {
	mutex sync.RWMutex
	value int
}

// Increment 方法用于将计数器的值加一
func (c *Counter) Increment() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.value++
}

// Value 方法用于获取计数器的当前值
func (c *Counter) Value() int {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	return c.value
}

// Reset 方法用于将计数器的值重置为零
func (c *Counter) Reset() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.value = 0
}
