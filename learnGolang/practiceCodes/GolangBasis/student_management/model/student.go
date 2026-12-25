package model

import "errors"

// 学生结构体
type Student struct {
	ID     int
	Name   string
	Age    int
	Gender string
	Major  string
}

// 验证学生信息
func (s *Student) Validate() error {

	if s == nil {
		return errors.New("学生对象不能为空")
	}

	if s.ID <= 0 {
		return errors.New("学号必须大于0")
	}

	if s.Name == "" {
		return errors.New("姓名不能为空")
	}

	if s.Age < 1 || s.Age > 120 {
		return errors.New("年龄不合法")
	}

	if s.Gender == "" {
		return errors.New("性别不能为空")
	}

	if s.Major == "" {
		return errors.New("专业不能为空")
	}

	return nil
}
