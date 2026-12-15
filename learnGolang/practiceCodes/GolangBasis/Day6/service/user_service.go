package service

import (
	"fmt"

	"example.com/go-learning/day6/model"
	"example.com/go-learning/day6/notifier"
)

// 用户服务
type UserService struct {
	senders []notifier.Sender
}

// 构造函数
func NewUserService(senders ...notifier.Sender) *UserService {

	return &UserService{
		senders: senders,
	}
}

// 用户注册
func (s *UserService) RegisterUser(u *model.User) error {

	// 验证用户信息
	if err := u.Validate(); err != nil {
		return err
	}

	// 发送所有通知
	var firstErr error

	for _, sender := range s.senders {

		if err := sender.Send(u); err != nil {

			fmt.Println("通知发送失败：", err)

			if firstErr == nil {
				firstErr = err
			}
		}
	}

	return firstErr
}
