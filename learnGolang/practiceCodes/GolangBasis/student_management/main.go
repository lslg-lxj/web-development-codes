package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"student_management/model"
	"student_management/service"
)

// 添加学生
func addStudent(reader *bufio.Reader, s service.StudentManager) {

	var id int
	var age int

	fmt.Print("请输入学号：")
	fmt.Scanln(&id)

	// 判断学号是否重复，重复则重新输入
	// Note:if的判断条件必须是Boolean类型
	// 不能直接使用s.GetStudent(id) != nil，因为s.GetStudent(id)返回的是(*model.Student, error)，不是Boolean类型。
	for {
		value, err := s.GetStudent(id)
		// fmt.Println(value, err)
		if err == nil && value != nil {
			fmt.Print("学号已存在，请重新输入：")
			fmt.Scanln(&id)
		} else {
			break
		}
	}

	fmt.Print("请输入姓名：")
	name, _ := reader.ReadString('\n')

	fmt.Print("请输入年龄：")
	fmt.Scanln(&age)

	fmt.Print("请输入性别：")
	gender, _ := reader.ReadString('\n')

	fmt.Print("请输入专业：")
	major, _ := reader.ReadString('\n')

	student := &model.Student{
		ID:     id,
		Name:   strings.TrimSpace(name),
		Age:    age,
		Gender: strings.TrimSpace(gender),
		Major:  strings.TrimSpace(major),
	}

	if err := s.AddStudent(student); err != nil {
		fmt.Println("添加失败：", err)
		return
	}

	fmt.Println("学生添加成功！")
}

// 删除学生
func deleteStudent(reader *bufio.Reader, s service.StudentManager) {

	var id int

	fmt.Print("请输入要删除的学号：")
	fmt.Scanln(&id)

	if err := s.DeleteStudent(id); err != nil {
		fmt.Println("删除失败：", err)
		return
	}

	fmt.Println("删除成功！")
}

// 更新学生信息
func updateStudent(reader *bufio.Reader, s service.StudentManager) {

	var id int
	var age int

	fmt.Print("请输入要修改的学号：")
	fmt.Scanln(&id)

	fmt.Print("请输入新姓名：")
	name, _ := reader.ReadString('\n')

	fmt.Print("请输入新年龄：")
	fmt.Scanln(&age)

	fmt.Print("请输入新性别：")
	gender, _ := reader.ReadString('\n')

	fmt.Print("请输入新专业：")
	major, _ := reader.ReadString('\n')

	student := &model.Student{
		ID:     id,
		Name:   strings.TrimSpace(name),
		Age:    age,
		Gender: strings.TrimSpace(gender),
		Major:  strings.TrimSpace(major),
	}

	if err := s.UpdateStudent(student); err != nil {
		fmt.Println("修改失败：", err)
		return
	}

	fmt.Println("修改成功！")
}

// 查询学生信息
func getStudent(reader *bufio.Reader, s service.StudentManager) {

	var id int

	fmt.Print("请输入要查询的学号：")
	fmt.Scanln(&id)

	student, err := s.GetStudent(id)

	if err != nil {
		fmt.Println("查询失败：", err)
		return
	}

	fmt.Println("\n========== 学生信息 ==========")

	fmt.Println("学号：", student.ID)
	fmt.Println("姓名：", student.Name)
	fmt.Println("年龄：", student.Age)
	fmt.Println("性别：", student.Gender)
	fmt.Println("专业：", student.Major)
}

// 展示所有学生列表
func listStudents(s service.StudentManager) {

	students := s.ListStudents()

	if len(students) == 0 {
		fmt.Println("当前没有学生信息！")
		return
	}

	fmt.Println("\n========== 学生列表 ==========")

	for _, student := range students {
		fmt.Println("学号：", student.ID)
		fmt.Println("姓名：", student.Name)
		fmt.Println("年龄：", student.Age)
		fmt.Println("性别：", student.Gender)
		fmt.Println("专业：", student.Major)
	}
}

func main() {

	// 创建学生管理服务
	studentService := service.NewStudentService()

	// 创建输入读取器
	reader := bufio.NewReader(os.Stdin)

	for {

		fmt.Println("\n========== 学生信息管理系统 ==========")
		fmt.Println("1. 添加学生")
		fmt.Println("2. 删除学生")
		fmt.Println("3. 修改学生")
		fmt.Println("4. 查询学生")
		fmt.Println("5. 展示所有学生")
		fmt.Println("0. 退出系统")
		fmt.Print("请选择操作：")

		// 用 `ReadString` 相比 `fmt.Scan`，更适合一次性读取一整行，不容易出现缓冲区残留问题。
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {

		case "1":

			addStudent(reader, studentService)

		case "2":

			deleteStudent(reader, studentService)

		case "3":

			updateStudent(reader, studentService)

		case "4":

			getStudent(reader, studentService)

		case "5":

			listStudents(studentService)

		case "0":

			fmt.Println("退出系统！")
			return

		default:

			fmt.Println("无效操作，请重新输入！")
		}
	}
}
