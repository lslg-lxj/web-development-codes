package model

import (
	"errors"
)

// 用户结构体
type User struct {
	Name  string
	Email string
	Phone string
}

// 用户信息验证
func (u *User) Validate() error {
	if u == nil {
		return errors.New("用户对象不能为空")
	}
	if u.Name == "" {
		return errors.New("用户名不能为空")
	}
	if u.Email == "" {
		return errors.New("邮箱不能为空")
	}
	if u.Phone == "" {
		return errors.New("手机号不能为空")
	}
	return nil
}
