package notifier

import (
	"fmt"

	"example.com/go-learning/day6/model"
)

// 短信通知器
type SMSSender struct{}

func (s *SMSSender) Send(u *model.User) error {

	fmt.Printf(
		"发送短信通知给用户：%s，手机号：%s\n",
		u.Name,
		u.Phone,
	)

	return nil
}
