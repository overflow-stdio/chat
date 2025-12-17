package main

import (
	"fmt"
	"learning/src/main/model"
	"math"
	"strconv"
	"unsafe"
)

// 全局变量
var n1 = 100
var (
	n2    = 200
	n3    = 300
	name2 = "Jerry"
)

func printHello() {
	fmt.Println("Hello word")
	fmt.Println("(zmk\tmale\tjiangsu\thjw)\n")
}

func main() {
	printHello()
	var i, j, k int
	fmt.Println("i = ", i, ", j = ", j, ", k = ", k)
	var num = 10.1
	fmt.Println("num = ", num)
	name := "tom"
	fmt.Println("name = ", name)
	// 多变量使用
	var a, b, c = 100, "tom", 10.1
	fmt.Println("a = ", a, ", b = ", b, ", c = ", c)
	aa, bb, cc := 100, "tom", 10.1
	fmt.Println("aa = ", aa, ", bb = ", bb, ", cc = ", cc)
	// 全局变量
	fmt.Println("n1 = ", n1, ", n2 = ", n2, ", n3 = ", n3)

	// + : 字符串拼接、加法
	var school = "USTC"
	var major = "SE"
	fmt.Println(school + major)

	// 有符号整数有范围
	// int8 : -128 ~ 127
	var testI int8 = -128
	fmt.Println("testI + ", testI)

	// byte : 0 ~ 255
	var charC byte = 255
	fmt.Println("charC = ", charC)

	var n100 = 100
	// 整数默认为int类型
	// 格式化输出格式 %T
	fmt.Printf("n100 的数据类型 : %T, 占用的字节数 : %d\n", n100, unsafe.Sizeof(n100))

	// float64精度更高，默认float64
	var price32 float32 = 9.0000009001
	var price64 float64 = 9.0000009001
	var price = 9.1
	var price1000 = 1e3
	fmt.Printf("price 的数据类型是 %T , 占用的字节数 %d\n", price, unsafe.Sizeof(price))
	fmt.Println("price32 = ", price32, "\nprice64 = ", price64)
	fmt.Println("price1000 :", price1000)

	// go 没有专门二段字符类型，一般用byte
	var c1 byte = 'a'
	fmt.Printf("c1 : %d, c1 = %c\n", c1, c1)
	var c2 int = '北'
	fmt.Printf("c1 : %d, c2 : %c\n", c2+10, c2+10)

	var b1 = false
	fmt.Println("b1 : ", b1, ", b1 所占的字节数 : ", unsafe.Sizeof(b1))

	// go中字符串不可变
	// 字符串拼接，+留在上面一行
	var address string = "hefei, " +
		"China"
	fmt.Println(address)
	// 反引号，以字符串的原生形式输出，包括换行和空格
	code := `
package test

import "fmt"

func main() {
	fmt.Println("hello word")
}
	`
	fmt.Println(code)

	var sid string
	fmt.Printf("sid = %v\n", sid)

	// 需要显示转换（无论从低精度到高精度）
	var i32 int32 = 100
	var f32 float32 = float32(i32)
	// 被转换的是变量存储的数据(即值)，变量本身的数据类型并没有变化!
	fmt.Printf("f32 : %v, i32 的数据类型 %T\n", f32, i32)

	// 截断取模
	var num111 int64 = 999999
	var num222 int8 = int8(num111)
	fmt.Printf("numm222 : %v\n", num222)

	// 类型转换
	var n11 int32 = 12
	var n22 int8
	n22 = int8(n11) + 127
	fmt.Printf("n22 : %v\n", n22)

	// 基本数据类型转string类型
	var num99 int = 99
	var numf float64 = 0.1
	var boo bool = true
	var c99 byte = 'c'
	var str99 string
	str99 = fmt.Sprintf("%d %f %t %c\n", num99, numf, boo, c99)
	fmt.Println("str99 :", str99)

	fmt.Println(strconv.FormatBool(boo))
	fmt.Println(strconv.FormatFloat(numf, 'f', 10, 64))
	fmt.Println(strconv.FormatInt(int64(num99), 10))
	fmt.Println(strconv.Itoa(num99))
	fmt.Println(strconv.FormatBool(boo))

	var strBool = "true"
	var strBoolTrans bool
	// 使用 _ 忽略返回参数
	// 如果转换失败，则使用默认值
	strBoolTrans, _ = strconv.ParseBool(strBool)
	fmt.Printf("strBoolTrans ：%v, data type : %T\n", strBoolTrans, strBoolTrans)
	var strInt = "12345"
	var strIntTrans int64
	strIntTrans, _ = strconv.ParseInt(strInt, 10, 64)
	fmt.Printf("strIntTrans : %v, data type : %T\n", strIntTrans, strIntTrans)
	var strFloat = "123.456"
	var strFloatTrans float64
	strFloatTrans, _ = strconv.ParseFloat(strFloat, 64)
	fmt.Printf("strFloatTrans : %v, data type : %T\n", strFloatTrans, strFloatTrans)

	// 指针
	var numP int = 10
	var ptr *int = &numP
	fmt.Printf("numP : %v, address : %v\n", *ptr, ptr)
	fmt.Printf("ptr : %v, address : %v\n", ptr, &ptr)

	var num101 int = 9
	var ptr101 *int = &num101
	fmt.Println(num101)
	*ptr101 = 10
	fmt.Println(num101)

	// 如果变量名、函数名、常量名首字母大写，则可以被其他的包访问;如果首字母小写，则只能在本包中使
	fmt.Println(model.HeroName)

	// 两个操作数都是整数，那么结果也是整数
	fmt.Println(10 / 4)
	fmt.Println(10.0 / 4)
	fmt.Println(10 / 3)   // 1
	fmt.Println(-10 / 3)  // -1  a % b = a - a / b * b
	fmt.Println(10 / -3)  // 1
	fmt.Println(-10 / -3) // -1
	// i++ 只能单独使用

	var days int = 97
	var week int = days / 7
	var day int = days % 7
	fmt.Println("week : ", week, ", day : ", day)

	var huashi float32 = 134.2
	var sheshi float32 = (huashi - 100) * 5.0 / 9
	fmt.Printf("sheshi : %v\n", sheshi)

	var age int = 40
	if age >= 18 && age <= 60 {
		fmt.Println("age is between 18 and 60.")
	}

	numA := 10
	numB := 20
	numA ^= numB
	numB ^= numA
	numA ^= numB
	fmt.Println("numA : ", numA, ", numB : ", numB)

	// 运算符优先级
	// 括号；单目；算术；移位；关系；位；逻辑；赋值；逗号
	numC := 0
	var numMax int
	if numA > numB {
		numMax = numA
	} else {
		numMax = numB
	}
	if numC > numMax {
		numMax = numC
	}
	fmt.Println("numMax : ", numMax)

	// 输入
	//var studentName string
	//fmt.Println("请输入学生姓名:")
	//fmt.Scanln(&studentName)
	//fmt.Println("studentName : ", studentName)
	//var studentAge int
	//fmt.Println("请输入学生年龄:")
	//fmt.Scanf("%d", &studentAge)
	//fmt.Println("studentAge : ", studentAge)

	testNum := 13
	fmt.Printf("%v, %b, %o\n", testNum, testNum, testNum)
	// 八进制
	var numO int = 011
	fmt.Printf("numO : %v\n", numO)
	// 十六进制
	var numH int = 0x11
	fmt.Printf("numH : %v\n", numH)

	// 左移补0, 右移动补符号位
	fmt.Printf("%v, %v, %v, %v\n", 1<<2, -1<<2, 1>>2, -1>>2)
	fmt.Println(-2 ^ 2) // 按照补码来算

	if myAge := 20; myAge > 18 {
		fmt.Printf("age is larger than 18\n")
	}

	//var studentScore int
	//fmt.Scanf("%d", &studentScore)
	//if studentScore == 100 {
	//	fmt.Println("BMW")
	//} else if studentScore > 80 { // else if 不能换行
	//	fmt.Println("iPhone")
	//} else if studentScore >= 60 {
	//	fmt.Println("iPad")
	//} else {
	//	fmt.Println("nothing")
	//}

	// if后面不能是赋值表达式

	var aEq float64 = 3
	var bEq float64 = 100
	var cEq float64 = 6
	var delta float64 = bEq*bEq - 4*aEq*cEq
	if delta < 0 {
		fmt.Println("no answer.")
	} else if delta == 0 {
		fmt.Printf("one answer : %f\n", -(-bEq)/(2*aEq))
	} else {
		fmt.Printf("two answer : %f & %f\n", -(-bEq-math.Sqrt(delta))/(2*aEq), -(-bEq+math.Sqrt(delta))/(2*aEq))
	}

	//var month int
	//fmt.Println("请输入月份")
	//fmt.Println("请输入年龄")
	//fmt.Scanf("%d %d", &month, &age)
	//if month >= 4 && month <= 10 {
	//	if age >= 18 && age <= 60 {
	//		fmt.Println("60")
	//	} else if age < 18 {
	//		fmt.Println("30")
	//	} else {
	//		fmt.Println("20")
	//	}
	//} else {
	//	if age >= 18 && age <= 60 {
	//		fmt.Println("40")
	//	} else {
	//		fmt.Println("20")
	//	}
	//}

	//var weekOfDay byte
	//fmt.Scanf("%c", &weekOfDay)
	//switch weekOfDay {
	//case '1':
	//	fmt.Println("周一")
	//case '2':
	//	fmt.Println("周二")
	//default:
	//	fmt.Println("其他")
	//}

	//var myScore int
	//fmt.Scanf("%d", &myScore)
	//fmt.Println("myScore : ", myScore)
	//switch {
	//case myScore >= 90:
	//	fmt.Println("优秀")
	//	fallthrough // 穿透一层
	//case myScore >= 75:
	//	fmt.Println("良好")
	//case myScore >= 60:
	//	fmt.Println("及格")
	//default:
	//	fmt.Println("不及格")
	//}

	//var myChar byte
	//fmt.Scanf("%c", &myChar)
	//switch myChar {
	//case 'a', 'b', 'c', 'd', 'e':
	//	fmt.Printf("%c\n", myChar-32)
	//case 'A', 'B', 'C', 'D', 'E':
	//	fmt.Printf("%c\n", myChar+32)
	//default:
	//	fmt.Println("other")
	//}

	for i := 1; i <= 10; i++ {
		fmt.Printf("Where attention goes, energy flow. %d\n", i)
	}

	loop := 1
	for loop <= 10 {
		fmt.Printf("Where attention goes, energy flow. %d\n", loop)
		loop++
	}

	loop = 1
	for {
		fmt.Printf("Where attention goes, energy flow. %d\n", loop)
		loop++
		if loop == 11 {
			break
		}
	}

	var myString string = "hello word北京"
	myString2 := []rune(myString)        // 转化为切片
	for i = 0; i < len(myString2); i++ { // 按照字节来进行遍历，而一个汉字在UTF-8编码下占三个字节，所以需要使用切片
		fmt.Printf("%c", myString2[i])
	}
	fmt.Println()

	for idx, val := range myString { // 按照字符进行遍历
		fmt.Printf("%d : %c\n", idx, val)
	}

	for i = 1; i <= 100; i++ {
		if i%9 == 0 {
			fmt.Printf("%d ", i)
		}
	}
	fmt.Println()

	for i = 0; i <= 6; i++ {
		fmt.Printf("%d + %d = 6\n", i, 6-i)
	}

	// 类似 while 循环
	var sumNum int
	var curNum int
	for {
		if sumNum > 100 {
			fmt.Printf("curNum : %d, sumNum : %d\n", curNum-1, sumNum)
			break
		}
		sumNum += curNum
		curNum++
	}

	// 类似 do while 循环
	sumNum = 0
	curNum = 0
	for {
		sumNum += curNum
		curNum++
		if sumNum > 100 {
			fmt.Printf("curNum : %d, sumNum : %d\n", curNum-1, sumNum)
			break
		}
	}

	//var sumScore int
	//var totalScore int
	//var curScore int
	//var averageScore float64
	//var numOfClass int = 2
	//var numOfStudent int = 5
	//for i := 1; i <= numOfClass; i++ {
	//	sumScore = 0
	//	for j := 1; j <= numOfStudent; j++ {
	//		fmt.Printf("请输入第 %d 个班中第 %d 个学生的成绩:\n", i, j)
	//		fmt.Scanln(&curScore)
	//		sumScore += curScore
	//	}
	//	averageScore = float64(sumScore) / float64(numOfStudent)
	//	fmt.Printf("第 %d 班级的总分是 %d, 平均分是 %f\n", i, sumScore, averageScore)
	//	totalScore += sumScore
	//}
	//averageScore = float64(totalScore) / float64(numOfStudent*numOfClass)
	//fmt.Printf("所有班级的总分是 %d, 平均分是 %f\n", totalScore, averageScore)

	//var jinzita int
	//fmt.Println("请输入金字塔的高度:")
	//fmt.Scanln(&jinzita)
	//for i := 1; i <= jinzita; i++ {
	//	for j := 1; j <= jinzita-i; j++ {
	//		fmt.Printf(" ")
	//	}
	//	for j := 1; j <= 2*i-1; j++ {
	//		if j == 1 || j == 2*i-1 || i == jinzita {
	//			fmt.Printf("*")
	//		} else {
	//			fmt.Printf(" ")
	//		}
	//	}
	//	fmt.Println()
	//}

	for i := 1; i <= 9; i++ {
		for j := 1; j <= i; j++ {
			fmt.Printf("%d * %d = %d\t", i, j, i*j)
		}
		fmt.Println()
	}

	//var tryTime int
	//var currentNum int
	//var lastNum int
	//for {
	//	rand.Seed(time.Now().UnixNano())
	//	currentNum = rand.Intn(100) + 1
	//	if currentNum == lastNum {
	//		continue
	//	}
	//	lastNum = currentNum
	//	fmt.Printf("curNum : %d\n", currentNum)
	//	tryTime++
	//	if currentNum == 99 {
	//		fmt.Printf("第 %d 次猜中\n", tryTime)
	//		break
	//	}
	//}

	//lable1:
	//	for i := 0; i < 10; i++ {
	//		for j := 0; j < 10; j++ {
	//			fmt.Printf("i = %d, j = %d\n", i, j)
	//			if j == 6 {
	//				break lable1
	//			}
	//		}
	//	}

here:
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			if j == 2 {
				continue here
				// 类似 break
			}
			fmt.Printf("i = %d, j = %d\n", i, j)
		}
	}

	fmt.Println("hello 1")
	goto lable1
	fmt.Println("hello 2")
	fmt.Println("hello 3")
lable1:
	fmt.Println("hello 4")
	fmt.Println("hello 5")

}
