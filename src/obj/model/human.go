package model

import "fmt"

// 首字母大写可以直接使用
// 首字母小写，使用工厂模式
type human struct {
	name string
	age  int
}

// 工厂模式
func NewHuman(name string, age int) *human {
	return &human{
		name: name,
		age:  age,
	}
}

func (h *human) Show() {
	fmt.Printf("human : {Name : %v, Age : %v}\n", h.name, h.age)
}

func (h *human) GetName() string {
	return h.name
}

func (h *human) GetAge() int {
	return h.age
}
