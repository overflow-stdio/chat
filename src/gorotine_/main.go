package main

import (
	"fmt"
	"math"
	"sync"
	"time"
)

// 协程
// 独立的栈空间
// 共享程序堆空间
// 调度由用户控制
// 协程是轻量级的线程，是逻辑态的，很容易就能起上万个协程（C或者Java可以起多线程，但是是内核态的）

// 如果主线程退出，那么协程也会退出
// MPG 模式
// M：主线程；P：协程执行所需的上下文；G：协程

func printHello() {
	for i := 1; i <= 10; i++ {
		fmt.Printf("printHello(), %v\n", i)
		time.Sleep(time.Second)
	}
}

var (
	myMap = make(map[int]int, 10)
	// 互斥锁
	lock sync.Mutex
)

// 计算各个数的阶乘，放入map中
func fact(n int, wg *sync.WaitGroup) {
	defer wg.Done()
	res := 1
	for i := 1; i <= n; i++ {
		res *= i
	}
	// 在写前和写后加锁
	lock.Lock()
	myMap[n] = res
	lock.Unlock()
}

// 管道
// 队列；FIFO；线程安全；有类型
const num = 1000000000

func main() {

	//// 开启携程
	//go printHello()
	//
	//for i := 1; i <= 10; i++ {
	//	fmt.Printf("main(), %v\n", i)
	//	time.Sleep(time.Second)
	//}

	//// 逻辑CPU个数
	//cpuNum := runtime.NumCPU()
	//fmt.Printf("runtime.NumCPU() : %v\n", cpuNum)
	//fmt.Printf("runtime.GOMAXPROCS() : %v\n", runtime.GOMAXPROCS(cpuNum))

	// 计数器
	//var wg sync.WaitGroup
	//
	//for i := 1; i <= 20; i++ {
	//	wg.Add(1)
	//	go fact(i, &wg)
	//}
	//
	//wg.Wait()
	//for i, v := range myMap {
	//	fmt.Printf("myMap[%v] : %v\n", i, v)
	//}

	//var myChannel chan int
	//// 使用管道前先初始化
	//myChannel = make(chan int, 3)
	//fmt.Printf("myChannel : %v, &myChannel : %v\n", myChannel, &myChannel)
	//
	//myChannel <- 10
	//num := 985
	//myChannel <- num
	//fmt.Printf("len(myChannel) : %v, cap(myChannel) : %v\n", len(myChannel), cap(myChannel))
	//
	//// 先进先出
	//myNum := <-myChannel
	//fmt.Printf("myNum : %v\n", myNum)
	//
	//fmt.Printf("len(myChannel) : %v, cap(myChannel) : %v\n", len(myChannel), cap(myChannel))

	//在没有使用协程的情况下，在空管道去取数据会报 deadlock 死锁
	//var allChan chan interface{}
	//allChan = make(chan interface{}, 3)
	//cat := Cat{name: "Tom", age: 24}
	//allChan <- cat
	//
	//outItem := <-allChan
	//// 类型断言
	//myCat := outItem.(Cat)
	//fmt.Printf("myCat.name : %v, myCat.age : %v\n", myCat.name, myCat.age)
	//fmt.Printf("outItem : %v\n", outItem)
	//
	//intChan := make(chan int, 3)
	//intChan <- 10
	//intChan <- 20
	//
	//close(intChan)
	//// 关闭后只可以读，不可以写
	//num1 := intChan
	//num2 := intChan
	//fmt.Printf("num1 : %v, num2 : %v\n", num1, num2)
	//
	//intChan2 := make(chan int, 100)
	//for i := 0; i < 100; i++ {
	//	intChan2 <- i * 2
	//}
	//// 只有管道关闭后才可以遍历访问管道里面的每个元素，如果没关闭，则会出现 deadlock
	//close(intChan2)
	//for v := range intChan2 {
	//	fmt.Printf("v : %v\n", v)
	//}

	//intChan := make(chan int, 50)
	//endChan := make(chan bool, 1)
	//
	//go WriteData(intChan)
	//go ReadData(intChan, endChan)
	//
	//for {
	//	// ok表示的是管道是否处在课读取的状态
	//	_, ok := <-endChan
	//	if !ok {
	//		break
	//	}
	//}

	// 管道实现
	//ch := make(chan Res, 100)
	//results := make(map[int]int, 100)
	//
	//for i := 1; i <= 100; i++ {
	//	go myFact(i, ch)
	//}
	//
	//for i := 1; i <= 100; i++ {
	//	tmp := <-ch
	//	results[tmp.n] = tmp.fact
	//}
	//
	//for i := 1; i <= 100; i++ {
	//	fmt.Printf("results[%v] : %v\n", i, results[i])
	//}

	//intChan := make(chan int, 2000)
	//resChan := make(chan int, 8)
	//var arr [8]int
	//targetSum := 0
	//for i := 1; i <= 2000; i++ {
	//	targetSum += i
	//	intChan <- i
	//}
	//close(intChan)
	//for i := 0; i < 8; i++ {
	//	go fetchNum(intChan, resChan)
	//}
	//for i := 0; i < 8; i++ {
	//	num, ok := <-resChan
	//	if !ok {
	//		break
	//	}
	//	arr[i] = num
	//}
	//sum := 0
	//for i := 0; i < 8; i++ {
	//	sum += arr[i]
	//	fmt.Printf("arr[%v] : %v\n", i, arr[i])
	//}
	//fmt.Printf("sum : %v, targetSum : %v\n", sum, targetSum)

	//primResChan := make(chan PrimRes, 10000)
	//var wg sync.WaitGroup
	//var res [10000]bool
	//for i := 0; i < 16; i++ {
	//	wg.Add(1)
	//	go judgePrimGoroutine(10000, i+1, primResChan, &wg)
	//}
	//go func() {
	//	wg.Wait()
	//	close(primResChan)
	//}()
	//
	//for {
	//	data, ok := <-primResChan
	//	if !ok {
	//		break
	//	}
	//	res[data.num-1] = data.isPrim
	//}
	//for i := 0; i < 10000; i++ {
	//	fmt.Printf("res[%v] : %v\n", i+1, res[i])
	//}

	//dataChan := make(chan int, num)
	//primResChan := make(chan PrimRes, num)
	//
	//start := time.Now().UnixNano()
	//var wg sync.WaitGroup
	//var res [num]bool
	//go func() {
	//	for i := 1; i <= num; i++ {
	//		dataChan <- i
	//	}
	//	close(dataChan)
	//}()
	//for i := 0; i < 16; i++ {
	//	wg.Add(1)
	//	go judgePrimGoroutine(dataChan, primResChan, &wg)
	//}
	//go func() {
	//	wg.Wait()
	//	end := time.Now().UnixNano()
	//	fmt.Printf("spend time : %v\n", float64(end-start)/1000000000)
	//	close(primResChan)
	//}()
	//
	//for {
	//	data, ok := <-primResChan
	//	if !ok {
	//		break
	//	}
	//	res[data.num-1] = data.isPrim
	//}
	//
	//start = time.Now().UnixNano()
	//for i := 1; i <= num; i++ {
	//	judgePrim(i)
	//}
	//end := time.Now().UnixNano()
	//fmt.Printf("spend time : %v\n", float64(end-start)/1000000000)
	//goroutineNum := runtime.NumCPU()
	//fmt.Printf("goroutineNum : %v\n", goroutineNum)

	//for i := 0; i < num; i++ {
	//	fmt.Printf("res[%v] : %v\n", i+1, res[i])
	//}

	//// 只写
	//var chan1 chan<- int
	//chan1 = make(chan int, 3)
	//chan1 <- 10
	////num := <- chan1
	//
	//var chan2 <-chan int
	//num := <-chan2
	//fmt.Printf("num : %v\n", num)
	////chan2 <- 10

	//intChan := make(chan int, 10)
	//for i := 1; i <= 10; i++ {
	//	intChan <- i
	//}
	//stringChan := make(chan string, 5)
	//for i := 1; i <= 5; i++ {
	//	stringChan <- fmt.Sprintf("string %v", i)
	//}
	//for {
	//	// 使用select从管道中读取数据
	//	select {
	//	case v := <-intChan:
	//		fmt.Printf("%v from intChan\n", v)
	//		time.Sleep(time.Second)
	//	case v := <-stringChan:
	//		fmt.Printf("%v from stringChan\n", v)
	//		time.Sleep(time.Second)
	//	default:
	//		return
	//	}
	//}

	go func() {
		defer func() {
			// recover() 获取出现的异常
			if err := recover(); err != nil {
				fmt.Printf("err\n")
			}
		}()
		var myMap map[int]string
		// 此处应该先 make
		myMap[0] = "golang"
	}()

	go func() {
		for i := 0; i < 10; i++ {
			fmt.Printf("hello\n")
			time.Sleep(time.Second)
		}
	}()

	for i := 0; i < 10; i++ {
		fmt.Printf("main()\n")
		time.Sleep(time.Second)
	}

}

type PrimRes struct {
	num    int
	isPrim bool
}

//func judgePrimGoroutine(totalNum int, idx int, primResChan chan PrimRes, wg *sync.WaitGroup) {
//	defer wg.Done()
//	for i := idx; i <= totalNum; i += 16 {
//		isPrim := judgePrim(i)
//		primResChan <- PrimRes{isPrim: isPrim, num: i}
//	}
//}

func judgePrimGoroutine(dataChan chan int, primResChan chan PrimRes, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		data, ok := <-dataChan
		if !ok {
			break
		}
		isPrim := judgePrim(data)
		primResChan <- PrimRes{isPrim: isPrim, num: data}
	}
}

func judgePrim(num int) bool {
	if num == 1 {
		return false
	}
	for i := 2; i <= int(math.Sqrt(float64(num))); i++ {
		if (num % i) == 0 {
			return false
		}
	}
	return true
}

func fetchNum(intChan chan int, resChan chan int) {
	res := 0
	for {
		time.Sleep(10 * time.Millisecond)
		num, ok := <-intChan
		if !ok {
			break
		}
		res += num
	}
	resChan <- res
}

func myFact(n int, ch chan Res) {
	res := 1
	for i := 1; i <= n; i++ {
		res *= i
	}
	ch <- Res{n, res}
}

type Res struct {
	n    int
	fact int
}

func WriteData(intChan chan int) {
	for i := 1; i <= 50; i++ {
		intChan <- i
		fmt.Printf("WriteData %v\n", i)
		time.Sleep(10 * time.Millisecond)
	}
	// 写完数据直接关闭管道
	close(intChan)
}

func ReadData(intChan chan int, endChan chan bool) {
	for {
		v, ok := <-intChan
		if !ok {
			break
		}
		fmt.Printf("ReadData %v\n", v)
	}
	endChan <- true
	close(endChan)
}

type Cat struct {
	name string
	age  int
}
