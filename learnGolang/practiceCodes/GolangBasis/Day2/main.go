package main

import "fmt"

// func main() {
// 	// fmt.Println("Hello, World!")

// 	// 创建数组
// 	// arr := [5]int{1, 2, 3, 4, 5}
// 	// 遍历数组
// 	// for i := 0; i < len(arr); i++ {
// 	// 	fmt.Println(arr[i])
// 	// }

// 	// 创建一个字符切片
// 	// 方式1：使用字面量
// 	// slice := []int{'a', 'b', 'c', 'd', 'e'}
// 	// 遍历切片
// 	// for i := 0; i < len(slice); i++ {
// 	// 	fmt.Printf("%c\n", slice[i])
// 	// }

// 	// 方式2：使用make函数创建切片
// 	// make函数的语法：make([]T, len, cap)
// 	slice2 := make([]int, 5, 10)
// 	fmt.Println("slice2:", slice2)

// 	// 添加元素
// 	slice2 = append(slice2, 1, 2, 3)
// 	fmt.Println("slice2 after append:", slice2)

// 	// 删除元素
// 	slice2 = slice2[:len(slice2)-1]
// 	fmt.Println("slice2 after delete:", slice2)

// 	index := 5
// 	slice2 = append(slice2[:index], slice2[index+1:]...)
// 	fmt.Println("slice2 after removing index 5:", slice2)

// 	// slice遍历
// 	for i := 0; i < len(slice2); i++ {
// 		fmt.Println(slice2[i])
// 	}

// 	// range遍历
// 	for index, value := range slice2 {
// 		fmt.Printf("index: %d, value: %d\n", index, value)
// 	}
// 	fmt.Println("----------------------")

// 	// Map的使用
// 	// 创建一个map
// 	// 1. 使用字面量创建map
// 	map1 := map[string]int{
// 		"apple":  5,
// 		"banana": 10,
// 	}
// 	fmt.Println("map1:", map1)

// 	// 2. 使用make函数创建map
// 	map2 := make(map[string]int)
// 	map2["orange"] = 15
// 	map2["grape"] = 20
// 	fmt.Println("map2:", map2)

// 	// Map遍历
// 	for key, value := range map1 {
// 		fmt.Printf("key: %s, value: %d\n", key, value)
// 	}

// 	// Map增删查改
// 	map1["pear"] = 25 // 添加元素
// 	fmt.Println("map1 after adding pear:", map1)

// 	// 删除元素
// 	delete(map1, "banana")
// 	fmt.Println("map1 after deleting banana:", map1)

// 	// 查找元素
// 	// 使用双返回值
// 	value, exists := map1["apple"]
// 	if exists {
// 		fmt.Println("apple exists with value:", value)
// 	} else {
// 		fmt.Println("apple does not exist")
// 	}
// }

type Student struct {
	ID    string
	Name  string
	Age   int
	Major string
}

// 定义学生管理器
type StudentManager struct {
	Students []Student
	Index    map[string]int
}

// 添加学生
func (m *StudentManager) AddStudent(s Student) {

	if _, exists := m.Index[s.ID]; exists {
		fmt.Println("学生已经存在")
		return
	}

	m.Students = append(m.Students, s)

	m.Index[s.ID] = len(m.Students) - 1

	fmt.Println("添加成功")
}

// 查询学生
func (m *StudentManager) FindStudent(id string) {

	index, exists := m.Index[id]

	if !exists {
		fmt.Println("学生不存在")
		return
	}

	fmt.Printf("学号：%s，姓名：%s，年龄：%d，专业：%s\n",
		m.Students[index].ID,
		m.Students[index].Name,
		m.Students[index].Age,
		m.Students[index].Major)
}

// 修改学生年龄
func (m *StudentManager) UpdateStudent(id string, age int) {

	index, exists := m.Index[id]

	if !exists {
		fmt.Println("学生不存在")
		return
	}

	m.Students[index].Age = age

	fmt.Println("修改成功")
}

// 删除学生
func (m *StudentManager) DeleteStudent(id string) {

	index, exists := m.Index[id]

	if !exists {
		fmt.Println("学生不存在")
		return
	}

	m.Students = append(
		m.Students[:index],
		m.Students[index+1:]...,
	)

	delete(m.Index, id)

	// 重新建立索引
	for i, student := range m.Students {
		m.Index[student.ID] = i
	}

	fmt.Println("删除成功")
}

// 展示全部学生
func (m *StudentManager) ShowAll() {

	for _, student := range m.Students {

		fmt.Printf("学号：%s，姓名：%s，年龄：%d，专业：%s\n",
			student.ID,
			student.Name,
			student.Age,
			student.Major)
	}
}

func main() {

	// 初始化管理器
	manager := StudentManager{
		Students: []Student{},
		Index:    make(map[string]int),
	}

	// 添加学生
	manager.AddStudent(Student{
		ID:    "1001",
		Name:  "张三",
		Age:   22,
		Major: "计算机科学与技术",
	})

	manager.AddStudent(Student{
		ID:    "1002",
		Name:  "李四",
		Age:   23,
		Major: "软件工程",
	})

	// 查询学生
	manager.FindStudent("1001")

	// 修改学生
	manager.UpdateStudent("1001", 24)

	// 展示全部学生
	fmt.Println("全部学生：")
	manager.ShowAll()

	// 删除学生
	manager.DeleteStudent("1002")

	// 再次展示
	fmt.Println("删除后的学生：")
	manager.ShowAll()
}
