package service

import (
	"errors"
	"fmt"
	"student_management/model"
)

// 编译时检查 StudentService 是否实现了 StudentManager 接口
// 即实现了接口中的所有方法，如果没有实现，则编译器会报错。
var _ StudentManager = (*StudentService)(nil)

// 学生管理接口
type StudentManager interface {
	AddStudent(student *model.Student) error

	DeleteStudent(id int) error

	UpdateStudent(student *model.Student) error

	GetStudent(id int) (*model.Student, error)

	ListStudents() []*model.Student
}

// 学生管理服务
// students: 用于存储学生对象的 Slice，按添加顺序保存。
// studentMap: 用于存储学生对象的 Map，使用学号作为键，方便快速查找。
type StudentService struct {
	students   []*model.Student
	studentMap map[int]*model.Student
}

// 创建学生管理服务
func NewStudentService() *StudentService {
	// 初始化学生管理服务
	// 创建一个空的 Slice 和一个空的 Map
	return &StudentService{
		students:   make([]*model.Student, 0),
		studentMap: make(map[int]*model.Student),
	}
}

// 添加学生
// 属于学生管理服务的 AddStudent 方法，用于添加学生信息。
// 首先验证学生信息是否合法，然后检查学号是否重复，最后将学生信息添加到 Slice 和 Map 中。
func (s *StudentService) AddStudent(student *model.Student) error {

	// 验证学生信息
	if err := student.Validate(); err != nil {
		return err
	}

	// 检查学号是否重复
	// if _, exists := s.studentMap[student.ID]; exists {
	// 	return errors.New("学生学号已经存在")
	// }

	// 添加到 Slice
	s.students = append(s.students, student)

	// 添加到 Map
	// 将学生信息添加到 Map 中，使用学号作为键，学生对象作为值。
	s.studentMap[student.ID] = student

	return nil
}

// 删除学生
func (s *StudentService) DeleteStudent(id int) error {

	// 检查学生是否存在
	if _, exists := s.studentMap[id]; !exists {
		return errors.New("学生不存在")
	}

	// 删除 Map 中的数据
	delete(s.studentMap, id)

	// 删除 Slice 中的数据
	for i, student := range s.students {

		if student.ID == id {

			s.students = append(
				s.students[:i],
				s.students[i+1:]...,
			)

			break
		}
	}

	return nil
}

// 更新学生
func (s *StudentService) UpdateStudent(student *model.Student) error {

	if err := student.Validate(); err != nil {
		return err
	}

	oldStudent, exists := s.studentMap[student.ID]

	if !exists {
		return errors.New("学生不存在")
	}

	// 修改原有对象
	oldStudent.Name = student.Name
	oldStudent.Age = student.Age
	oldStudent.Gender = student.Gender
	oldStudent.Major = student.Major

	return nil
}

// 查询
func (s *StudentService) GetStudent(id int) (*model.Student, error) {

	student, exists := s.studentMap[id]

	if !exists {
		return nil, errors.New("学生不存在")
	}

	return student, nil
}

// 展示
// 返回一个slice，包含所有学生对象。
func (s *StudentService) ListStudents() []*model.Student {
	fmt.Println("ListStudents called, number of students:", len(s.students))
	return s.students
}
