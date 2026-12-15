package main

import (
	"fmt"
)

// 用户结构
type User struct {
	Username string
	Age      int
}

// 用户注册
func register(username string, age int) (User, error) {
	// 检查用户名是否为空
	if username == "" {
		return User{}, fmt.Errorf("用户名不能为空")
	}
	// 用户名长度校验
	if len(username) < 3 || len(username) > 20 {
		return User{}, fmt.Errorf("用户名长度必须在3到20个字符之间")
	}
	// 检查年龄是否有效
	if age < 0 {
		return User{}, fmt.Errorf("年龄必须为非负数")
	}
	return User{Username: username, Age: age}, nil
}

// 多返回值：计算和、差、商
func calculate(a, b float64) (float64, float64, float64, error) {
	if b == 0 {
		return 0, 0, 0, fmt.Errorf("除数不能为零")
	}
	return a + b, a - b, a / b, nil
}

func main() {
	// 注册用户
	user, err := register("Alice", -25)
	if err != nil {
		fmt.Println("注册失败:", err)
		return
	}
	fmt.Printf("注册成功: %+v\n", user)

	sum, diff, quotient, err := calculate(10, 0)
	if err != nil {
		fmt.Println("计算失败:", err)
		return
	}
	fmt.Printf("计算成功: 和=%v, 差=%v, 商=%v\n", sum, diff, quotient)
}
