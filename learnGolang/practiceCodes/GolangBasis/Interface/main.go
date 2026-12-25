package main

import "fmt"

// 定义接口
type Payment interface {
	Pay(amount float64) error
	Refund(amount float64) error
}

// 定义结构体
type WeChatPay struct{}

func (w WeChatPay) Pay(amount float64) error {
	fmt.Println("微信支付：", amount)
	return nil
}

// func (w WeChatPay) Refund(amount float64) error {
// 	fmt.Println("微信退款：", amount)
// 	return nil
// }
// func main() {
// 	var payment Payment = WeChatPay{}
// 	payment.Pay(100.0)
// 	// payment.Refund(50.0)
// }

// 指针接收者与值接收者实现接口
type Speaker interface {
	Speak()
}

type Dog struct{}

// 值接收者
func (d Dog) Speak() {
	fmt.Println("汪汪")
}

// 指针接收者
// func (d *Dog) Speak() {
// 	fmt.Println("汪汪")
// }

// func main() {
// 	var s1 Speaker = &Dog{}
// 	var s2 Speaker = Dog{}

// 	s1.Speak()
// 	s2.Speak()
// }

// var声明和短变量声明

// func (d *Dog) Speak() {
// 	fmt.Println("汪汪")
// }

// func main() {
// 	// 短变量声明
// 	dog := Dog{}
// 	// var dog Speaker = Dog{}
// 	dog.Speak()

// 	fmt.Println("dog变量的值：", dog)
// 	fmt.Println("dog变量的地址：", &dog)
// 	fmt.Println("dog变量的类型：", fmt.Sprintf("%T", dog))

// }

// 动态类型和动态值
// func main() {
// 	var s Speaker = Dog{}

// 	fmt.Printf("动态类型：%T\n", s)
// 	fmt.Printf("动态值：%v\n", s)
// }

// 空接口
type Empty interface{}

// func main() {
// 	var data interface{}

// 	data = 100
// 	fmt.Println(data)

// 	data = "Hello Go"
// 	fmt.Println(data)

// 	data = true
// 	fmt.Println(data)

// 	data = []int{1, 2, 3}
// 	fmt.Println(data)
// }

// 类型断言
// func main() {
// 	// var data any = "Hello Go"

// 	var data any = 100

// 	// 使用双返回值
// 	value, ok := data.(string)
// 	if !ok {
// 		fmt.Println("data 不是 string 类型")
// 		return
// 	} else {
// 		fmt.Println("类型断言成功")
// 		fmt.Println(value)
// 		fmt.Println(len(value))
// 	}
// }

// nil接口陷阱
// func main() {
// 	var data any
// 	fmt.Println(data == nil)  //true
// }

type User struct {
	Name string
}

func main() {
	var user *User = nil

	var data any = user

	fmt.Println(user == nil)
	fmt.Println(data == nil)
}
