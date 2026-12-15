package main

import (
	"fmt"

	"example.com/go-learning/day6/model"
	"example.com/go-learning/day6/notifier"
	"example.com/go-learning/day6/service"
)

// 编译期接口检查
var _ notifier.Sender = (*notifier.EmailSender)(nil)
var _ notifier.Sender = (*notifier.SMSSender)(nil)
var _ notifier.Sender = (*notifier.SiteSender)(nil)

func main() {

	// 创建通知器
	emailSender := &notifier.EmailSender{}
	smsSender := &notifier.SMSSender{}
	siteSender := &notifier.SiteSender{}

	// 依赖注入
	userService := service.NewUserService(
		emailSender,
		smsSender,
		siteSender,
	)

	// 创建用户
	user := &model.User{
		Name:  "Alice",
		Email: "alice@example.com",
		Phone: "13800138000",
	}

	// 注册用户
	if err := userService.RegisterUser(user); err != nil {
		fmt.Println("注册失败：", err)
		return
	}

	fmt.Println("用户注册成功！")
}
