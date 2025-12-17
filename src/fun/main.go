package main

import (
	"errors"
	"fmt"
	model "learning/src/main/model"
	"os"
	"strconv"
	"strings"
	"time"
)

// 全局变量
var age int = test1()

// 函数外不能执行
// name := "tom"
// 等价于 var name string 和 name = "tom" 赋值语句不能在函数体外部执行

func printAge() {
	age := 2
	fmt.Printf("age : %d\n", age)
}

// 全局匿名函数
var (
	fun1 = func(n1 int, n2 int) int {
		return n1 + n2
	}
)

// 闭包
// AddUpper 是一个函数，返回的是一个匿名函数，引用到了函数外的n，所以这个匿名函数和n形成一个整体，构成闭包
// 这边的n只初始化一次，因此每调用一次进行累计
// 函数和引用的变量构成闭包
func AddUpper() func(int) int {
	var n int = 10
	var str = "hello"
	return func(x int) int {
		n += x
		str += string(36) // 36 : $
		fmt.Printf("str : %s\n", str)
		return n
	}
}

// 判断是否有后缀，如果没有，那么加上指定后缀
// suffix 和返回的匿名函数构成闭包
// 闭包的好处：会把匿名函数引用到的变量保存下来，留着下次再用
func makeSuffix(suffix string) func(string) string {
	return func(name string) string {
		if !strings.HasSuffix(name, suffix) {
			return name + suffix
		}
		return name
	}
}

func test1() int {
	fmt.Println("test1()...")
	return 1
}

// 引入的包的全局变量定义 -> 引入的包的init -> 全局变量定义 -> init -> main
func init() {
	fmt.Println("init()...")
}

// 支持对返回值进行命名
func getSumAndSub(a int, b int) (sum int, sub int) {
	sum = a + b
	sub = a - b
	return
}

type myFun func(int, int) (int, int)

func main() {
	var n1 float64 = 13.1
	var n2 float64 = 3.1
	var op byte = '-'
	ret := model.Cal(n1, n2, op)
	fmt.Printf("ret = %.2f\n", ret)
	fmt.Println(model.HeroName)
	var n int = 10
	test(&n)
	fmt.Printf("n : %d\n", n)
	fmt.Printf("&n : %d\n", &n)
	var a int = 10
	var b int = 20
	res1, res2 := getSumAndSub(a, b)
	fmt.Printf("%d + %d = %d, %d - %d = %d\n", a, b, res1, a, b, res2)
	testAgg(4)
	fmt.Printf("斐波那契数列第 %d 项 : %d\n", 6, fib(6))

	fun := getSumAndSub
	fmt.Printf("fun 的类型是 %T, getSumAndSub 的类型是 %T\n", fun, getSumAndSub)
	res1, res2 = fun(10, 20)
	fmt.Printf("%d %d\n", res1, res2)
	res1, res2 = myGetSumAndSub(fun, 10, 20)
	fmt.Printf("%d %d\n", res1, res2)

	type myInt int
	var number myInt
	number = 40
	n = int(number) // 重定义的类型不能直接赋值，需要类型转换
	fmt.Printf("number : %d\n", number)

	res5 := calSum(10, 1, 20, -1, 9)
	fmt.Printf("res5 : %d\n", res5)

	var number1 int = 10
	var number2 int = 20
	swap(&number1, &number2)
	fmt.Printf("number1 : %d, number2 : %d\n", number1, number2)

	// 匿名函数
	result1 := func(n1 int, n2 int) int {
		return n1 + n2
	}(10, 20)
	fmt.Printf("result1 : %d\n", result1)

	// 给匿名函数起别名
	myNewFun := func(n1 int, n2 int) int {
		return n1 + n2
	}
	result2 := myNewFun(10, 20)
	fmt.Printf("result2 : %d\n", result2)

	// 闭包
	addUpper := AddUpper()
	fmt.Println(addUpper(1)) // 11
	fmt.Println(addUpper(2)) // 13
	fmt.Println(addUpper(3)) // 16

	f := makeSuffix(".jpg")
	fmt.Printf("处理后 : %s\n", f("winter"))
	fmt.Printf("处理后 : %s\n", f("winter.jpg"))
	fmt.Printf("处理后 : %s\n", f("winter.avi"))

	sumOfTwoNumber := sum(10, 20)
	fmt.Printf("sumOfTwoNumber : %d\n", sumOfTwoNumber)

	fmt.Printf("age : %d\n", age)
	printAge()

	str := "hello北" // 8，一个汉字占三个字节
	fmt.Printf("str : %s, str len : %d\n", str, len(str))
	// 遍历含有中文的字符串，需要将其转化为rune切片
	str2 := []rune(str)
	for i := 0; i < len(str2); i++ {
		fmt.Printf("%c ", str2[i])
	}
	fmt.Println()

	num, err := strconv.Atoi("12a3")
	if err != nil {
		fmt.Printf("error : %v\n", err)
	} else {
		fmt.Printf("num : %d\n", num)
	}

	// int转string
	str = strconv.Itoa(123)
	fmt.Printf("str : %s\n", str)

	// 字符串转byte[]
	var bytes = []byte("hello go")
	fmt.Printf("bytes : %v\n", bytes)

	str = string([]byte{97, 98, 99})
	fmt.Printf("str : %s\n", str)

	// 十进制转对应进制的字符串
	str = strconv.FormatInt(123, 2)
	fmt.Printf("123 对应的二进制 : %s\n", str)

	fmt.Printf("%v\n", strings.Contains("abcabc", "cab"))

	fmt.Printf("%v\n", strings.Count("abcabcabc", "abc"))

	// 不区分大小写
	fmt.Printf("%v\n", strings.EqualFold("abc", "ABC"))
	// 区分大小写
	fmt.Printf("%v\n", "abc" == "ABC")

	// 区分大小写
	fmt.Printf("%d\n", strings.Index("ustc1958", "ustc"))
	fmt.Printf("%d\n", strings.LastIndex("ustc1958ustc", "ustc"))

	// -1代表替换所有
	fmt.Printf("%s\n", strings.Replace("go语言，go语言，go语言", "go", "GO", -1))

	// 拆分
	fmt.Printf("%v\n", strings.Split("hello word go", " "))

	fmt.Printf("%s\n", strings.ToLower("Go"))
	fmt.Printf("%s\n", strings.ToUpper("Go"))

	fmt.Printf("%s\n", strings.TrimSpace("    abc   "))
	fmt.Printf("%s\n", strings.Trim("!!!!    hello!!!   ", " !"))

	fmt.Printf("%v\n", strings.HasSuffix("image.jpg", "jpg"))
	fmt.Printf("%v\n", strings.HasPrefix("image.jpg", "image"))

	fmt.Printf("current time : %v, type : %T\n", time.Now(), time.Now())
	fmt.Printf("year : %v, month : %v, day : %v, hour : %v, minute : %v, second : %v\n", time.Now().Year(), int(time.Now().Month()), time.Now().Day(), time.Now().Hour(), time.Now().Minute(), time.Now().Second())

	fmt.Println(time.Now().Format("2006/01/02 15:04:05"))

	// 休眠 1 秒
	//time.Sleep(1000 * time.Millisecond)
	//fmt.Printf("wake up\n")
	//curNum := 1
	//for {
	//	time.Sleep(1000 * time.Millisecond)
	//	fmt.Printf("curNum : %d\n", curNum)
	//	if curNum == 2 {
	//		break
	//	}
	//	curNum++
	//}
	fmt.Printf("time.Now().Unix() : %v\n", time.Now().Unix())
	fmt.Printf("time.Now().UnixNano() : %v\n", time.Now().UnixNano())

	time1 := time.Now().UnixNano()
	ans := test3()
	time2 := time.Now().UnixNano()
	fmt.Printf("test3() 花费时间 : %v 纳秒( %v 毫秒)\n", time2-time1, (time2-time1)/1000000)
	fmt.Printf("and : %v\n", ans)

	num1 := 100
	fmt.Printf("num1 : %d, &num1 : %v, num1 的类型 : %T\n", num1, &num1, num1)
	// new : 给值类型进行内存分配
	num2 := new(int)
	fmt.Printf("num2 : %d, *num2 : %v, &num2 : %v, num2 的类型 : %T\n", num2, *num2, &num2, num2)
	*num2 = 20
	fmt.Printf("num2 : %d, *num2 : %v, num2 的类型 : %T\n", num2, *num2, num2)

	// 错误处理
	ret1 := calDiv(10, 0) // panic
	fmt.Printf("ret1 : %v\n", ret1)

	test4()

}

func test4() {
	// 报错
	err := readConf("config.in")
	if err != nil {
		fmt.Printf("err : %v\n", err)
		// 终止程序
		//panic(err)
	}
}

// 自定义错误
func readConf(fileName string) (err error) {
	if fileName == "config.ini" {
		fmt.Printf("read %v successfully.\n", fileName)
		return nil
	} else {
		// 返回一个自定义的异常
		return errors.New("read config.ini fail")
	}
}

func calDiv(n1 int, n2 int) int {
	// 后置defer处理，保证程序不会崩溃
	defer func() {
		// recover() 捕获异常
		err := recover()
		if err != nil {
			fmt.Printf("err : %v\n", err)
			// 日志打点
		}
	}()
	return n1 / n2
}

func test3() int {
	sum := 0
	for i := 0; i < 100000000; i++ {
		sum += i
	}
	return sum
}

func myGetSumAndSub(myfun myFun, num1 int, num2 int) (int, int) {
	return myfun(num1, num2)
}

func test(n *int) {
	*n = *n + 1
	fmt.Printf("n : %d\n", *n)
	fmt.Printf("&n : %d\n", n)
}

func testAgg(n int) {
	if n > 2 {
		n--
		testAgg(n)
	} else {
		fmt.Printf("n = %d\n", n)
	}
}

func fib(n int) int {
	if n == 1 || n == 2 {
		return 1
	}
	return fib(n-1) + fib(n-2)
}

// go不支持传统的函数重载

// 可变参数，放在最后
func calSum(n int, args ...int) (sum int) {
	sum = n
	for i := 0; i < len(args); i++ {
		sum += args[i]
	}
	return
}

// 值传递：
// int系列，float系列，bool，string，数组，结构体
// 引用传递：
// 指针，slice切片，map，chan管道，interface
func swap(n1 *int, n2 *int) {
	tmp := *n1
	*n1 = *n2
	*n2 = tmp
}

func sum(n1 int, n2 int) int {
	// 执行到defer时，先不执行，将defer后面的内容压入独立的栈(defer栈)
	// 当函数执行完毕之后，按照先入的方式出栈
	// defer在将语句入栈时，也会将对应的变量值来进行值拷贝
	defer fmt.Printf("n1 = %d\n", n1) // 10
	defer fmt.Printf("n2 = %d\n", n2) // 20
	n1++                              // 11
	n2++                              // 21
	res := n1 + n2
	fmt.Printf("res = %d\n", res)
	return res
}

// defer最佳实践
func testFile() {
	file, _ := os.Open("")
	defer file.Close()
}
