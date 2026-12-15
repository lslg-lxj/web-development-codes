package notifier

import (
	"fmt"

	"example.com/go-learning/day6/model"
)

// 网站通知器
type SiteSender struct{}

func (s *SiteSender) Send(u *model.User) error {

	fmt.Printf(
		"发送网站通知给用户：%s，手机号：%s\n",
		u.Name,
		u.Phone,
	)

	return nil
}
