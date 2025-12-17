package main

import (
	"encoding/json"
	"fmt"
	"learning/src/obj/model"
	"math"
)

type integer int

type matrix33 [3][3]int

func main() {
	// 结构体是值类型
	// go支持面向对象编程特性（封装，继承，多态）
	var cats [3]Cat
	cats[0].Name = "Tom"
	cats[0].Age = 2
	cats[0].Color = "blue"
	cats[1].Name = "John"
	cats[1].Age = 4
	cats[1].Color = "black"
	cats[2].Name = "Jerry"
	cats[2].Age = 3
	cats[2].Color = "white"
	for _, cat := range cats {
		fmt.Printf("cat.Name : %v, cat.Age : %v, cat.Color : %v\n", cat.Age, cat.Name, cat.Color)
	}

	// 数据是连续存储的
	tom := cats[0]
	// 结构体的所有字段在内存中是连续的
	fmt.Printf("&tom : %p, &tom.Name : %p. &tom.Age : %p, &tom.Color : %p\n", &tom, &tom.Name, &tom.Age, &tom.Color)
	fmt.Printf("tom.ptr : %v, tom.slice : %v, \n", tom.ptr, tom.slice)
	// map slice 必须先make，再使用
	tom.slice = make([]int, 10)
	tom.catMap = make(map[int]int)
	tom.slice[0] = 1
	tom.catMap[1] = 1
	fmt.Printf("tom.slice : %v, tom.catMap : %v\n", tom.slice, tom.catMap)

	// 结构体是值传递（深拷贝）
	modifyCat(tom)
	fmt.Printf("tom : %v\n", tom)
	// 传的是地址，引用传递
	modifyCatPtr(&tom)
	fmt.Printf("tom : %v\n", tom)

	// 值传递
	tomCopy := tom
	tom.Age++
	fmt.Printf("tom : %v\n", tom)
	fmt.Printf("tomCopy : %v\n", tomCopy)

	// 引用传递
	tomCopyPtr := &tom
	tom.Age++
	fmt.Printf("tom : %v\n", tom)
	fmt.Printf("&tom : %p\n", &tom)
	fmt.Printf("tomCopyPtr : %p, &tomCopyPtr : %p\n", tomCopyPtr, &tomCopyPtr)
	fmt.Printf("Age : %c\n", (*tomCopyPtr).Age) // 括号不能少，因为.的运算及比*高

	p1 := Person{"Tom", 24}
	fmt.Printf("p1 : %v\n", p1)

	// 结构体指针
	var p2 *Person = new(Person)
	p2.Name = "John" // 语法糖 (*p2).Name = "John"
	p2.Age = 20
	fmt.Printf("*p2 : %v\n", *p2)

	// 结构体指针
	var p3 *Person = &Person{}
	p3.Name = "Jerry"
	p3.Age = 21
	fmt.Printf("*p3 : %v\n", *p3)

	var rect Rect
	var len int = 10
	var width int = 5
	var lenPtr *int = &len
	var widthPtr *int = &width
	rect.length = lenPtr
	rect.width = widthPtr
	// 连续
	fmt.Printf("&rect.length : %p, &rect.width : %p\n", &rect.length, &rect.width)
	// 指针指向的地址不连续
	fmt.Printf("rect.length : %p, rect.width : %p\n", rect.length, rect.width)

	var a A
	a.Num = 10
	var b B
	b.Num = 20
	// 字段名、字段类型、字段个数都相同，才可以进行强制类型转换
	a = A(b)
	fmt.Printf("a : %v, b : %v\n", a, b)
	var aa AA
	// aa = a 直接赋值不行，编译器认为A和AA是两个不同的数据类型
	aa = AA(a)
	fmt.Printf("aa : %v\n", aa)

	monster := Monster{"Tom", 20}
	monsterJson, err := json.Marshal(monster)
	if err == nil {
		// 打印出首字母小写，因为struct中给定的结构体字段的标签
		fmt.Printf("monsterJson : %v\n", string(monsterJson))
	} else {
		fmt.Printf("err : %v\n", err)
	}

	// 调用方法
	monster.show()
	// 值传递，函数内部的修改对外部不可见
	fmt.Printf("monster.Name : %v\n", monster.Name)

	var circle Circle
	fmt.Printf("&circle : %p\n", &circle)
	circle.r = 10
	area := circle.area()
	fmt.Printf("area : %v\n", area)

	//area2 := (&circle).areaPtr()
	// 上面的写法和下面的写法等价
	area2 := circle.areaPtr()
	fmt.Printf("area2 : %v\n", area2)

	var i integer = 32
	i.print()
	i.add()
	i.print()

	var m Monster = Monster{"tom", 20}
	fmt.Println(&m)

	var rectangle Rectangle = Rectangle{10, 20}
	fmt.Printf("rectangle circle : %v\n", rectangle.calCircle())
	fmt.Printf("rectangle area : %v\n", rectangle.calArea())

	var cal Calculator = Calculator{20, 10}
	fmt.Println(cal.cal('+'))
	fmt.Println(cal.cal('-'))
	fmt.Println(cal.cal('*'))
	fmt.Println(cal.cal('/'))

	var matrix matrix33 = matrix33{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	matrix.print()
	matrix.t()
	fmt.Println("after t")
	matrix.print()

	// 普通的函数，定义的传参是传地址，那么在调用的时候也需要传地址；定义的传参是传结构体，那么在调用的时候也是传结构体
	printName1(m)
	//printName1(&m) // 有问题
	printName2(&m)

	// 对于结构体的方法
	// 不管调用形式如何，真正决定调用效果的还是方法写的时候传参数还是引用
	m.printName3()
	(&m).printName3() // 形式上是地址拷贝，但实际上还是值拷贝
	m.printName4()    // 形式上看是值拷贝，但实际上还是地址拷贝
	fmt.Printf("m.Name : %v\n", m.Name)
	(&m).printName4()

	var student Student = Student{
		name:   "Tom",
		gender: "male",
		age:    20,
		id:     1,
		score:  90.9,
	}
	fmt.Println(student.say())

	//var aaa float64
	//var bb float64
	//var cc float64
	//fmt.Println("aaa : ")
	//fmt.Scanln(&aaa)
	//fmt.Println("bb : ")
	//fmt.Scanln(&bb)
	//fmt.Println("cc : ")
	//fmt.Scanln(&cc)
	//var cube Cube = Cube{aaa, bb, cc}
	//fmt.Printf("c.getV() : %v\n", cube.getV())

	var c *Cube = &Cube{20, 30, 40}
	fmt.Printf("c.getV() : %v\n", c.getV())

	// 不能跨包访问小写字母开头的类
	//var human model.human = model.human{
	//	Name: "Jack",
	//	Age:  20,
	//}

	// 返回的是指针
	var human = model.NewHuman("Jack", 20)
	fmt.Printf("human : %v\n", *human)
	fmt.Printf("human : {name : %v, age : %v}\n", human.GetName(), human.GetAge())
	human.Show()
}

type Cube struct {
	a float64
	b float64
	c float64
}

func (cube *Cube) getV() float64 {
	return cube.a * cube.b * cube.c
}

type Student struct {
	name   string
	gender string
	age    int
	id     int
	score  float64
}

func (student *Student) say() string {
	infoStr := fmt.Sprintf("student{name : %v, gender : %v, age : %v, id : %v, score : %v}\n", student.name, student.gender, student.age, student.id, student.score)
	return infoStr
}

func (m Monster) printName3() {
	fmt.Printf("m.Name : %v\n", m.Name)
}

func (m *Monster) printName4() {
	m.Name = "Jack"
	fmt.Printf("m.Name : %v\n", m.Name)
}

func printName1(m Monster) {
	fmt.Printf("m.Name : %v\n", m.Name)
}

func printName2(m *Monster) {
	fmt.Printf("m.Name : %v\n", m.Name)
}

func (matrix *matrix33) t() {
	for i := 0; i < len(matrix); i++ {
		for j := 0; j < len(matrix[0]); j++ {
			if i < j {
				tmp := matrix[i][j]
				matrix[i][j] = matrix[j][i]
				matrix[j][i] = tmp
			}
		}
	}
}

func (matrix *matrix33) print() {
	for i := 0; i < len(matrix); i++ {
		for j := 0; j < len(matrix[0]); j++ {
			fmt.Printf("%v\t", matrix[i][j])
		}
		fmt.Println()
	}
}

type Calculator struct {
	num1 float64
	num2 float64
}

func (cal Calculator) cal(c byte) float64 {
	switch c {
	case '+':
		return cal.num1 + cal.num2
	case '-':
		return cal.num1 - cal.num2
	case '*':
		return cal.num1 * cal.num2
	case '/':
		return cal.num1 / cal.num2
	default:
		fmt.Println("undefined byte")
		return 0
	}
}

type Rectangle struct {
	length float64
	width  float64
}

func (r *Rectangle) calArea() float64 {
	return r.length * r.width
}

func (r *Rectangle) calCircle() float64 {
	return (r.length + r.width) * 2
}

type Circle struct {
	r int
}

// 值传递
func (c Circle) area() float64 {
	return math.Pi * float64(c.r) * float64(c.r)
}

// 引用传递
func (c *Circle) areaPtr() float64 {
	//return math.Pi * float64((*c).r) * float64((*c).r)
	// 编译器语法糖
	fmt.Printf("c : %p\n", c)
	c.r = 20
	return math.Pi * float64(c.r) * float64(c.r)
}

type Monster struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

// 调用 fmp.Println() 时，会自动调用 String() 方法
// 引用传递，速度更快
func (m *Monster) String() string {
	return fmt.Sprintf("m.Name : %v, m.Age : %v\n", m.Name, m.Age)
}

// 给Monster绑定一份方法
// m 表示函数调用方，和函数传参类型
func (m Monster) show() {
	// 值传递
	m.Name = "Jerry"
	fmt.Println(m)
}

type Rect struct {
	length, width *int
}

// 各个属性有初始值
// 引用数据类型的初始值nil, 空map，空slice，需要先分配内存
type Cat struct {
	Name   string
	Age    int
	Color  string
	ptr    *int
	slice  []int
	catMap map[int]int
}

type Person struct {
	Name string
	Age  int
}

type A struct {
	Num int
}

type AA A

type B struct {
	Num int
}

func modifyCat(cat Cat) {
	cat.Age++
}

func modifyCatPtr(cat *Cat) {
	cat.Age++
}

// 自定义的类型也可以绑定方法
// 方法名小写，只能在本包内访问
// 方法名大写，可以再本包和其他包访问
func (i integer) print() {
	fmt.Printf("i : %v\n", i)
}

// 引用传递
func (i *integer) add() {
	(*i)++
}
