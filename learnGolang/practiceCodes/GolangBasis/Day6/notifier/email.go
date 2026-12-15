package notifier

import (
	"fmt"

	"example.com/go-learning/day6/model"
)

// 邮件通知器
type EmailSender struct{}

func (e *EmailSender) Send(u *model.User) error {

	fmt.Printf(
		"发送邮件通知给用户：%s，邮箱：%s\n",
		u.Name,
		u.Email,
	)

	return nil
}
