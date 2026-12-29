package service

import (
	"Day4/model"
)

// CountService 是一个计数服务，提供对计数器的操作
type CountService struct {
	counter *model.Counter
}

// NewCountService 创建一个新的 CountService 实例
func NewCountService() *CountService {
	return &CountService{
		counter: &model.Counter{},
	}
}

func (s *CountService) Increment() {
	s.counter.Increment()
}

func (s *CountService) Value() int {
	return s.counter.Value()
}

func (s *CountService) Reset() {
	s.counter.Reset()
}
