package main

import (
	"errors"
	"fmt"
)

// 定义用户结构
type User struct {
	ID       string
	Username string
	Age      int
}

// 输出用户信息
func (u *User) PrintInfo(msg string) {
	if u == nil {
		fmt.Println(msg, "用户不存在")
		return
	}
	fmt.Printf("%s 用户ID: %s, 用户名: %s, 年龄: %d\n", msg, u.ID, u.Username, u.Age)
}

// 创建新用户
func CreateUser(id string, username string, age int) (User, error) {
	p := new(User)

	if id == "" || username == "" || age <= 0 {
		return *p, errors.New("参数错误")
	}
	p.ID = id
	p.Username = username
	p.Age = age
	return *p, nil
}

// 修改用户年龄
// 这个方法是一个指针接收者方法
// 它可以直接修改调用它的User实例的Age字段，而不需要返回新的User实例
// 相当于面向对象里 “给 User 这个类型加一个成员方法”
func (u *User) UpdateAge(age int) {

	if u == nil {
		fmt.Println("用户不存在")
		return
	}

	u.Age = age
}

// 修改用户名
func (u *User) UpdateName(username string) error {
	if username == "" {
		return errors.New("用户名不能为空")
	}
	u.Username = username
	return nil
}

// func main() {
// 	// 创建新用户
// 	user, err := CreateUser("1", "Alice", 25)
// 	if err != nil {
// 		fmt.Println("创建用户失败", err)
// 		return
// 	}
// 	user.PrintInfo("创建用户成功")

// 	p := &user
// 	// 修改用户年龄
// 	p.UpdateAge(30)
// 	p.PrintInfo("修改年龄成功")

// 	// 修改用户名
// 	err = p.UpdateName("Bob")
// 	if err != nil {
// 		fmt.Println("修改用户名失败", err)
// 		return
// 	}
// 	p.PrintInfo("修改用户名成功")

// 	// 测试nil指针调用方法
// 	var nilUser *User
// 	nilUser.PrintInfo("nil用户信息")

// }

// 指针
// func changeAge(age *int) {
// 	*age = 30
// 	fmt.Println("changeAge函数内的age:", *age)
// 	fmt.Println("changeAge函数内的age地址:", age)
// }

// func main() {

// 	age := 22

// 	changeAge(&age)

// 	fmt.Println("main函数内的age:", age)
// 	fmt.Println("main函数内的age地址:", &age)
// }

// struct
type Student struct {
	Name string
	Age  int
}

// func main() {
// 	// 创建一个 Student 实例
// 	// student := Student{
// 	// 	Name: "Alice",
// 	// 	Age:  20,
// 	// }

// 	// 创建一个指向 Student 实例的指针
// 	// studentPtr := &student

// 	// 获取studentPtr的类型
// 	// fmt.Printf("studentPtr的类型: %T\n", studentPtr)

// 	// 访问结构体字段的两种方式
// 	// 方式一：通过解引用访问字段
// 	// fmt.Printf("通过解引用访问字段: Name: %s, Age: %d\n", (*studentPtr).Name, (*studentPtr).Age)

// 	// 方式二：直接使用指针访问字段，Go语言会自动解引用
// 	// fmt.Printf("自动解引用访问字段: Name: %s, Age: %d\n", studentPtr.Name, studentPtr.Age)

// 	// 创建结构体指针
// 	// 方式1：使用 & 操作符
// 	studentPtr1 := &Student{Name: "Bob", Age: 22}
// 	studentPtr1.Age = 23 // 修改字段值
// 	fmt.Printf("studentPtr1: Name: %s, Age: %d\n", studentPtr1.Name, studentPtr1.Age)

// 	// 方式2：使用 new 函数
// 	studentPtr2 := new(Student)
// 	studentPtr2.Name = "Charlie"
// 	studentPtr2.Age = 23
// 	fmt.Printf("studentPtr2: Name: %s, Age: %d\n", studentPtr2.Name, studentPtr2.Age)

// }

// 查看逃逸分析
func createValue() *int {

	x := 100

	return &x
}

func main() {

	p := createValue()

	println(*p)
}
