package main

import (
	"fmt"
	"learning/src/demo/model"
)

func main() {

	person := model.NewPerson("mike")
	if person != nil {
		fmt.Printf("person : %v\n", *person)
		person.SetSalary(34000)
		person.SetAge(24)
		fmt.Println(person)
	}

	pupil := &Pupil{}
	pupil.Student.name = "Tom"
	pupil.Student.age = 8
	pupil.testing()
	pupil.Student.setScore(90)
	pupil.Student.showInfo()

	graduate := &Graduate{}
	// 可以直接调用匿名结构体中的属性或者方法
	graduate.name = "Mike"
	graduate.age = 20
	graduate.setScore(90)
	graduate.setMajor("math")
	graduate.showInfo()
	fmt.Printf("graduate.major : %v\n", graduate.getMajor())

	graduate2 := Graduate{}
	// 赋值的时候就近原则
	graduate2.score = 10
	// 指定修改匿名结构体的数据（被就近原则覆盖）
	graduate2.Student.score = 20
	fmt.Printf("graduate2.getScore1() : %v\n", graduate2.getScore1())
	fmt.Printf("graduate2.getScore2() : %v\n", graduate2.getScore2())

	c := C{}
	// 需要制定是哪个匿名结构体的name
	c.A.name = "tom"

	d := D{}
	// 有名结构体在使用的时候，需要带上名字
	d.a.name = "tom"
	d.int = 100
	fmt.Printf("d : %v\n", d)

	// 初始化时给匿名结构体赋值
	cc := C{&A{"tom", 20}, &B{"jack", 99}}
	cc1 := CC{A{"tom", 20}, B{"jack", 99}}
	fmt.Printf("cc : %v\n", cc)
	fmt.Printf("cc1 : %v\n", cc1)
}

type D struct {
	// 组合关系
	a   A // 有名结构体
	int   // 匿名字段是基本数据类型
}

type A struct {
	name string
	age  int
}

type B struct {
	name  string
	score float64
}

// 传匿名结构图指针
type C struct {
	*A
	*B
}

// 多重继承
type CC struct {
	A
	B
}

type Student struct {
	name  string
	age   int
	score int
}

func (student *Student) showInfo() {
	fmt.Printf("student : {name : %v, age : %v, age : %v}\n", student.name, student.age, student.score)
}

func (student *Student) setScore(score int) {
	student.score = score
}

func (student *Student) getScore1() int {
	return student.score
}

type Pupil struct {
	// 嵌入匿名机构提
	Student
}

func (pupil *Pupil) testing() {
	fmt.Println("pupil is testing")
}

type Graduate struct {
	Student
	major string
	score int
}

func (g *Graduate) getScore2() int {
	return g.score
}

func (graduate *Graduate) getMajor() string {
	return graduate.major
}

func (graduate *Graduate) setMajor(major string) {
	graduate.major = major
}
