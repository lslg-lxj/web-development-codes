package main

import "fmt"

// // Go自定义错误类型
// type test struct {
// 	msg string
// }

// // 实现 error 接口：方法名必须是 Error，返回 string
// func (t *test) Error() string {
// 	return t.msg
// }
// func main() {

// 	e := &test{msg: "自定义错误"}
// 	var err error = e
// 	println(err.Error())

// }

// 用户注册通知系统
// - 邮件通知。
// - 短信通知。
// - 同时发送多种通知。
// - 检查用户信息是否合法。
// - 使用 error 返回错误。
// - 可以增加新的通知方式，而不修改注册业务的核心逻辑。

// 增加编译期检查
var _ Sender = (*EmailSender)(nil)
var _ Sender = (*SMSSender)(nil)
var _ Sender = (*SiteSender)(nil)

type User struct {
	Name  string
	Email string
	Phone string
}
type Sender interface {
	Send(u *User) error
}

// 邮件通知
type EmailSender struct{}

// 短信通知
type SMSSender struct{}

// 站内通知
type SiteSender struct{}

func (e *EmailSender) Send(u *User) error {
	// 发送邮件通知
	fmt.Printf("发送邮件通知给用户: %s, 邮箱: %s\n", u.Name, u.Email)
	return nil
}

func (s *SMSSender) Send(u *User) error {
	// 发送短信通知
	fmt.Printf("发送短信通知给用户: %s, 手机号: %s\n", u.Name, u.Phone)
	return nil
}

func (s *SiteSender) Send(u *User) error {
	// 发送站内通知
	fmt.Printf("发送站内通知给用户: %s\n", u.Name)
	return nil
}

// 用户服务:使用构造函数注入依赖
type UserService struct {
	// 只能保存一个Sender接口类型的对象
	// sender Sender
	// 使用接口slice来保存多个Sender接口类型的对象
	senders []Sender
}

func NewUserService(senders ...Sender) *UserService {
	return &UserService{
		senders: senders,
	}
}

// 用户错误类型
type UserError struct {
	msg string
}

func (u *UserError) Error() string {
	return u.msg
}

func (u *User) Validate() error {
	if u == nil {
		return &UserError{msg: "用户对象不能为空"}
	}
	if u.Name == "" {
		return &UserError{msg: "用户名不能为空"}
	}
	if u.Email == "" {
		return &UserError{msg: "邮箱不能为空"}
	}
	if u.Phone == "" {
		return &UserError{msg: "手机号不能为空"}
	}
	return nil
}

func (s *UserService) RegisterUser(u *User) error {

	// 检查用户对象
	if u == nil {
		return &UserError{msg: "用户对象不能为空"}
	}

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

func main() {
	// 创建多个通知器
	emailSender := &EmailSender{}
	smsSender := &SMSSender{}
	siteSender := &SiteSender{}
	// 依赖注入
	userService := NewUserService(
		emailSender,
		smsSender,
		siteSender,
	)

	// 创建用户
	user := &User{
		Name:  "Alice",
		Email: "alice@example.com",
		Phone: "13800138000",
	}

	// 用户注册
	if err := userService.RegisterUser(user); err != nil {
		fmt.Println("注册失败：", err)
		return
	}

	fmt.Println("用户注册成功！")
}
