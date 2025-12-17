package main

import (
	"fmt"
	"reflect"
)

type Student struct {
	name string
	age  int
}

// 常量必须有默认值
// 必须初始化，不能修改
// 常量只能修饰基本数据类型（bool、string、int、float）
// 常亮是编译时就可以确定其值
const (
	num = 1000
)

const (
	a = iota
	b
	c
)

func reflectTest1(i interface{}) {
	numType := reflect.TypeOf(i) //
	numVal := reflect.ValueOf(i) // reflect.Value
	n1 := numVal.Int()           // 获取 reflect.Value 对应的真正数值
	n2 := n1 + 10
	fmt.Printf("n2 : %v\n", n2)
	// 将 reflect.Value 转化为 interface{}
	iv := numVal.Interface()
	num := iv.(int)
	fmt.Printf("num : %v\n", num)

	fmt.Printf("type: %v, val : %v\n", numType, numVal)
}

func reflectTest2(b interface{}) {
	// 反射本质是运行时的
	rType := reflect.TypeOf(b)
	rValue := reflect.ValueOf(b)
	fmt.Printf("rType : %v, rValue : %v\n", rType, rValue)
	iv := rValue.Interface()
	fmt.Printf("iv : %v, iv type : %T\n", iv, iv)
	// 也可以使用 switch 方式来进行断言
	iStu, ok := iv.(Student) // 类型断言
	if ok {
		fmt.Printf("iStu.name : %v, iStu.age : %v\n", iStu.name, iStu.age)
	}
	// 类型
	rKind1 := rValue.Kind()
	rKind2 := rType.Kind()
	fmt.Printf("rKind1 : %v, rKind2 : %v\n", rKind1, rKind2)

	// 常量也有访问的范围
	const (
		name = "tom"
	)

}

func reflectTest3(b interface{}) {
	numVal := reflect.ValueOf(b)
	numKind := numVal.Kind()
	fmt.Printf("numVal : %v\n", numKind)
	// 通过反射修改数值
	// Elem() 获取到了指正只指向的空间的内容
	numVal.Elem().SetInt(20)
}

func reflectTest4(b interface{}) {
	numVal := reflect.ValueOf(b)
	numType := numVal.Type()
	numKind := numVal.Kind()
	fmt.Printf("numType : %v, numKind ：%v\n", numType, numKind)
	i := numVal.Interface()
	f, ok := i.(float64)
	if ok {
		fmt.Printf("f : %v\n", f)
	}
}

func reflectTest5(b interface{}) {
	bVal := reflect.ValueOf(b)
	bVal.Elem().SetString("Jack")
}

// 定义了一个Monster
type Monster struct {
	Name  string `json:"name"`
	Age   int    `json:"monster_age"`
	Score float32
	Sex   string
}

func (s Monster) Print() {
	fmt.Println("---start---")
	fmt.Println(s)
	fmt.Println("---end---")
}

func (s Monster) GetSum(n1, n2 int) int {
	return n1 + n2
}

func (s Monster) Set(name string, age int, score float32, sex string) {
	s.Name = name
	s.Age = age
	s.Score = score
	s.Sex = sex
}

func TestStruct(b interface{}) {
	val := reflect.ValueOf(b)
	typ := reflect.TypeOf(b)
	kd := val.Kind()
	if kd != reflect.Struct {
		fmt.Printf("not struct")
		return
	}
	numField := val.NumField()
	fmt.Printf("numField : %v\n", numField)
	for i := 0; i < numField; i++ {
		fmt.Printf("Field : %v, value : %v\n", i, val.Field(i))
		// 获取标签
		tagVal := typ.Field(i).Tag.Get("json")
		if tagVal != "" {
			fmt.Printf("Field : %v, tag : %v\n", i, tagVal)
		}
	}
	numMethod := val.NumMethod()
	fmt.Printf("numMethod : %v\n", numMethod)
	// 方法是排序按照方法名的首字母来排序
	val.Method(1).Call(nil)
	var params []reflect.Value
	params = make([]reflect.Value, 2)
	params[0] = reflect.ValueOf(10)
	params[1] = reflect.ValueOf(20)
	res := val.Method(0).Call(params)
	fmt.Printf("res : %v", res[0].Int())
}

func main() {
	fmt.Printf("num : %v\n", num)

	var num int = 100
	reflectTest1(num)

	reflectTest3(&num)
	fmt.Printf("num : %v\n", num)

	stu := Student{name: "Tom", age: 24}
	reflectTest2(stu)

	// iota
	fmt.Printf("a : %v, b : %v, c : %v\n", a, b, c)

	reflectTest4(3.14)

	name := "Tom"
	reflectTest5(&name)
	fmt.Printf("name : %v\n", name)

	// 创建一个Monster实例
	monster := Monster{
		Name:  "Goblin",
		Age:   10,
		Score: 85.5,
		Sex:   "Male",
	}
	TestStruct(monster)

}
