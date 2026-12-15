package notifier

import (
	"example.com/go-learning/day6/model"
)

// 通知接口
type Sender interface {
	Send(u *model.User) error
}
