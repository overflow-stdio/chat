package main

import "fmt"

// 引用类型
// interface不能有变量
type Starter interface {
	Start()
}

type Stoper interface {
	Stop()
}

// 接口之间的继承
type Usb interface {
	Starter
	Stoper
}

type TypeC interface {
	Show()
}

type Phone struct {
}

// Phone 实现了 Usb 和 TypeC 两个接口
func (p Phone) Start() {
	fmt.Printf("phone start\n")
}

func (p Phone) Stop() {
	fmt.Printf("phone stop\n")
}

func (p Phone) Show() {
	fmt.Printf("phone show\n")
}

func (p Phone) Call() {
	fmt.Printf("phone call\n")
}

type Camera struct {
}

func (p Camera) Start() {
	fmt.Printf("Camera start\n")
}

func (p Camera) Stop() {
	fmt.Printf("Camera stop\n")
}

// 自定义数据类型也可以实现接口
type integer int

func (i integer) Start() {
	fmt.Printf("integer start\n")
}

func (i integer) Stop() {
	fmt.Printf("integer stop\n")
}

type Computer struct {
}

// 多态，根据传入实参，判断是phone还是camera
func (c Computer) work(usb Usb) {
	// usb 是接口，传的是地址
	usb.Start()
	// 类型断言
	phone, ok := usb.(Phone)
	if ok == true {
		phone.Call()
	}
	usb.Stop()
}

// 所有的结构体都实现了 Anything 接口
type Anything interface {
}

func main() {
	phone := Phone{}
	computer := Computer{}
	camera := Camera{}

	computer.work(phone)
	computer.work(camera)

	// 接口可以复制给实现了这个接口的结构体对象
	var usb Usb = phone
	usb.Stop()

	// 接口可以复制给实现了这个接口的自定义数据类型
	var i integer = 20
	usb = i

	var typeC TypeC = phone
	typeC.Show()

	// 任何变量都可以赋值给空接口
	var anything Anything = i
	fmt.Printf("anything : %v\n", anything)
	var t interface{} = i
	fmt.Printf("t : %v\n", t)

	// 多态数组
	var usbArr [3]Usb
	usbArr[0] = Phone{}
	usbArr[1] = Camera{}
	usbArr[2] = Phone{}
	for i := 0; i < len(usbArr); i++ {
		computer.work(usbArr[i])
	}

	var myPhone Phone
	var myUsb Usb
	myUsb = myPhone
	// 带检测的类型断言，不会陷入 panic
	// 判断 myUsb 是否是 Phone 类型的变量
	// 如果类型不匹配，则会报错
	newData, ok := myUsb.(Camera)
	if ok == true {
		fmt.Printf("convert sucess")
		fmt.Printf("newData : %v\n", newData)
	} else {
		fmt.Printf("convert fail")
	}
	myPhone.Call()

	var n1 float64 = 3.14
	var n2 float32 = 4.1
	var n3 int = 30
	var n4 string = "hello"
	n5 := Student{"Tom"}
	n6 := &Student{"Jack"}
	TypeJudge(n1, n2, n3, n4, n5, n6)
}

type Student struct {
	name string
}

func TypeJudge(items ...interface{}) {
	for _, item := range items {
		switch item.(type) {
		case bool:
			fmt.Printf("%v type : %T\n", item, item)
		case int:
			fmt.Printf("%v type : %T\n", item, item)
		case float64:
			fmt.Printf("%v type : %T\n", item, item)
		case string:
			fmt.Printf("%v type : %T\n", item, item)
		case byte:
			fmt.Printf("%v type : %T\n", item, item)
		case Student:
			fmt.Printf("%v type : %T\n", item, item)
		case *Student:
			fmt.Printf("%v type : %T\n", item, item)
		default:
			fmt.Printf("not found %v type : %T\n", item, item)
		}
	}
}
