package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	// 数组是值类型
	var arr [6]float64
	for i := 0; i < len(arr); i++ {
		arr[i] = float64(i) + 10
	}
	sum := 0.0
	for i := 0; i < len(arr); i++ {
		sum += arr[i]
		fmt.Printf("arr[%d] : %v\n", i, arr[i])
	}
	// 传的是切片，引用传递
	test(arr[:])
	// 传的是数组，值传递
	test1(arr)
	// 传的是指针，引用传递
	test2(&arr)
	for i := 0; i < len(arr); i++ {
		fmt.Printf("arr[%d] : %v\n", i, arr[i])
	}

	fmt.Printf("sum : %v, avg : %v\n", sum, sum/float64(len(arr)))

	fmt.Printf("&arr : %p\n", &arr)
	fmt.Printf("&arr[0] : %v, &arr[1] : %v\n", &arr[0], &arr[1])

	// 四种声明和初始化方式
	var numArr01 [3]int = [3]int{1, 2, 3}
	fmt.Printf("numArr01 : %v\n", numArr01)
	var numArr02 = [3]int{1, 2, 3}
	fmt.Printf("numArr02 : %v\n", numArr02)
	var numArr03 [3]int = [...]int{1, 2, 3}
	fmt.Printf("numArr03 : %v\n", numArr03)
	var numArr04 [3]int = [3]int{0: 1, 2: 2, 1: 3}
	fmt.Printf("numArr04 : %v\n", numArr04)

	for i, v := range arr {
		fmt.Printf("arr[%d] : %v\n", i, v)
	}

	// 数组的数据类型长度一旦声明，就无法动态改变
	var arr1 [3]int
	// arr1[0] = 1.1
	// 数组有初始值，字符串默认值是""，数值类型默认值是0，bool默认值false
	fmt.Printf("arr1 : %v\n", arr1)
	var arr2 [3]bool
	fmt.Printf("arr2 : %v\n", arr2)
	var arr3 [3]string
	fmt.Printf("arr3 : %v\n", arr3)

	var charArr [26]byte
	for i := 0; i < len(charArr); i++ {
		charArr[i] = byte(int('A') + i)
	}
	for i := 0; i < len(charArr); i++ {
		fmt.Printf("%c", charArr[i])
	}
	fmt.Println()

	var intArr [10]int = [10]int{90, 21, 99, 80, 78, 23, 76, 69, 97, 98}
	maxNum := intArr[0]
	maxIdx := 0
	totalSum := 0
	for i, v := range intArr {
		if v > maxNum {
			maxIdx = i
			maxNum = v
		}
		totalSum += v
	}
	fmt.Printf("maxNum : %v, maxIdx :%v\n", maxNum, maxIdx)
	totalAvg := float64(totalSum) / float64(len(intArr))
	fmt.Printf("totalAvg : %f\n", totalAvg)

	rand.Seed(time.Now().UnixNano())
	var randArr [10]int
	for i := 0; i < len(randArr); i++ {
		randArr[i] = rand.Intn(100)
	}
	for i := 0; i < len(randArr); i++ {
		fmt.Printf("%d ", randArr[i])
	}
	fmt.Println()
	fmt.Println("after reserve")
	randArrLen := len(randArr)
	for i := 0; i < randArrLen/2; i++ {
		tmp := randArr[i]
		randArr[i] = randArr[randArrLen-1-i]
		randArr[randArrLen-1-i] = tmp
	}
	for i := 0; i < randArrLen; i++ {
		fmt.Printf("%d ", randArr[i])
	}
	fmt.Println()

	// 切片：动态数组
	// [1, 3) 左闭右开
	/*
		struct slice {
			*int[5] ptr, // 通过make创建的切片中对应的这个数组对外不可见
			int len,
			int cap
		}
	*/
	slice1 := intArr[1:3]
	fmt.Printf("slice1 : %v\n", slice1)
	fmt.Printf("len(slice1) : %v\n", len(slice1)) // 长度
	fmt.Printf("cap(slice1) : %v\n", cap(slice1)) // 容量
	fmt.Printf("&intArr[1] : %p, &slice1[0] : %p, slice1 : %p, intArr : %p\n", &intArr[1], &slice1[0], slice1, intArr)
	// 修改slice，intArr也会变更，因为slice是引用数据类型
	slice1[0] = 22
	fmt.Printf("intArr[1] : %v\n", intArr[1])

	var slice []int = make([]int, 4, 10) // 切片类型，切片大小，切片容量
	fmt.Printf("slice : %v\n", slice)
	slice[0] = 10
	slice[2] = 20
	fmt.Printf("slice : %v\n", slice)

	var slice2 []int = []int{1, 2, 3}
	fmt.Printf("slice2 : %v, len(slice2) : %v, cap(slice2) : %v\n", slice2, len(slice2), cap(slice2))

	// 切片的遍历
	var arr5 [5]int = [5]int{1, 2, 3, 4, 5}
	slice3 := arr5[1:4]
	for i := 0; i < len(slice3); i++ {
		fmt.Printf("slice3[%d] = %d\n", i, slice3[i])
	}
	fmt.Println()
	for i, v := range slice3 {
		fmt.Printf("slice3[%d] = %d\n", i, v)
	}

	slice4 := slice3[1:2]
	fmt.Printf("slice4 : %v, slice4 : %p, &slice3[1] : %p, slice3 : %p\n", slice4, slice4, &slice3[1], slice3)
	fmt.Printf("len(slice4) : %v, cap(slice4) : %v\n", len(slice4), cap(slice4))
	slice4 = append(slice4, 10, 20)
	fmt.Printf("len(slice4) : %v, cap(slice4) : %v\n", len(slice4), cap(slice4))
	slice4 = append(slice4, 30)
	fmt.Printf("len(slice4) : %v, cap(slice4) : %v\n", len(slice4), cap(slice4))
	slice4 = append(slice4, slice4...) // 三个点别忘了
	fmt.Printf("len(slice4) : %v, cap(slice4) : %v\n", len(slice4), cap(slice4))

	var slice5 []int = make([]int, 5)
	copy(slice5, slice4) // slice4 拷贝到 slice5
	// 拷贝前后，数据是独立的
	fmt.Printf("slice5 : %v\n", slice5)

	// string 底层是一个byte数组
	// string 不是可变的
	str := "ustc1958"
	slice6 := str[4:]
	fmt.Printf("slice6 : %v\n", slice6)
	//str[0] = 'a'

	// 修改字符串可以通过切片来实现
	slice7 := []byte(str) // 可以处理英文和数字，不能处理中文，一个汉字占三个字节
	// 无法编辑汉字
	slice7[0] = 'a'
	// slice7[0] = '中'
	str = string(slice7)
	fmt.Printf("str : %v\n", str)

	// 如果要处理汉字
	str2 := "hello 中科大"
	slice8 := []rune(str2)
	slice8[6] = '南'
	str2 = string(slice8)
	fmt.Printf("str2 : %v\n", str2)

	slice9 := fib(8)
	fmt.Printf("slice9 : %v\n", slice9)

	slice10 := []int{5, 3, 6, 2, 1, 10}
	bubbleSort(slice10)
	fmt.Printf("slice10 : %v\n", slice10)

	idx := search(slice10, 2)
	if idx == -1 {
		fmt.Printf("idx : %v\n", idx)
	} else {
		fmt.Printf("not found\n")
	}

	idx = binSearch(slice10, 7)
	if idx == -1 {
		fmt.Printf("idx : %v\n", idx)
	} else {
		fmt.Printf("not found\n")
	}

	var twoDimArr [4][6]int
	rand.Seed(time.Now().UnixNano())
	for i := 0; i < len(twoDimArr); i++ {
		for j := 0; j < len(twoDimArr[i]); j++ {
			twoDimArr[i][j] = rand.Intn(100)
		}
	}
	for i := 0; i < len(twoDimArr); i++ {
		for j := 0; j < len(twoDimArr[i]); j++ {
			fmt.Printf("%d\t", twoDimArr[i][j])
		}
		fmt.Println()
	}
	fmt.Printf("&twoDimArr : %p, &twoDimArr[0][0] : %p, &twoDimArr[0] : %p\n", &twoDimArr, &twoDimArr[0][0], &twoDimArr[0])
	fmt.Printf("&twoDimArr[0][1] : %p, &twoDimArr[1][0] : %p\n", &twoDimArr[0][1], &twoDimArr[1][0])
	fmt.Printf("&twoDimArr[2][1] : %p, &twoDimArr[3][0] : %p\n", &twoDimArr[2][0], &twoDimArr[3][0])
	fmt.Printf("twoDimArr[0] : %v\n", twoDimArr[0])

	var twoDimArr2 [2][3]int = [2][3]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Printf("twoDimArr : %v\n", twoDimArr2)
	var sumClass [len(twoDimArr2)]int
	var totalScore int
	for i, v := range twoDimArr2 {
		for _, val := range v {
			fmt.Printf("%d ", val)
			sumClass[i] += val
			totalScore += val
		}
		fmt.Println()
	}
	var avgClass [len(twoDimArr2)]float64
	for i, _ := range avgClass {
		avgClass[i] = float64(sumClass[i]) / float64(len(twoDimArr2[i]))
	}
	for i := 0; i < len(avgClass); i++ {
		fmt.Printf("class : %d, avg score : %f\n", i+1, avgClass[i])
	}
	fmt.Printf("total avg score : %f", float64(totalScore)/(float64(len(twoDimArr2))*float64(len(twoDimArr2[0]))))

}

func fib(n int) []int {
	if n <= 0 {
		return nil
	}
	if n == 1 {
		ans := []int{1}
		return ans
	}
	if n == 2 {
		ans := []int{1, 1}
		return ans
	}
	ans := []int{1, 1}
	for i := 3; i <= n; i++ {
		ans = append(ans, ans[len(ans)-2]+ans[len(ans)-1])
	}
	return ans
}

// 传参的是切片
func test(arr []float64) {
	arr[0]++
}

// 传参数组的时候，需要加上数组长度，数组长度是数组的一部分
func test1(arr [6]float64) {
	arr[0]++
}

func test2(arr *[6]float64) {
	(*arr)[0] = 100
}

func test3(arr *[6]float64) {
	arr[0] = 100
}

// 排序
func bubbleSort(arr []int) {
	for i := 0; i < len(arr)-1; i++ {
		for j := 0; j < len(arr)-1-i; j++ {
			if arr[j] > arr[j+1] {
				tmp := arr[j]
				arr[j] = arr[j+1]
				arr[j+1] = tmp
			}
		}
	}
}

func search(arr []int, target int) int {
	for i := 0; i < len(arr); i++ {
		if arr[i] == target {
			return i
		}
	}
	return -1
}

func binSearch(arr []int, target int) int {
	l := 0
	r := len(arr) - 1
	for {
		if l > r {
			break
		}
		m := (l + r) / 2
		fmt.Printf("m : %v\n", m)
		if arr[m] < target {
			l = m + 1
		} else if arr[m] == target {
			return m
		} else {
			r = m - 1
		}
	}
	return -1
}
