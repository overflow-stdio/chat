package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	//fileName := "C:\\Users\\29465\\GolandProjects\\learning\\src\\file_\\test.txt"
	//file, err := os.Open(fileName)
	//if err != nil {
	//	fmt.Printf("open %v fail, err : %v\n", file, err)
	//}
	//fmt.Printf("file : %v\n", file)
	//
	//// 在函数退出时，需要关闭file
	//defer file.Close()
	//
	//// 带缓冲的
	//reader := bufio.NewReader(file)
	//for {
	//	// 读到一个换行符就结束
	//	string, err := reader.ReadString('\n')
	//	// 如果到文件末尾
	//	if err == io.EOF {
	//		break
	//	}
	//	fmt.Printf(string)
	//}
	//fmt.Println("end...")

	//content, newErr := ioutil.ReadFile(fileName)
	//if newErr != nil {
	//	fmt.Printf("open %v fail, err : %v", err)
	//}
	//fmt.Printf("content : %v\n", string(content))
	//
	//newFileName := "C:\\Users\\29465\\GolandProjects\\learning\\src\\file_\\test.txt"
	//// 写模式打开，如果文件不存在则创建
	//writeFile, err := os.OpenFile(newFileName, os.O_WRONLY|os.O_CREATE, 0666)
	//if err != nil {
	//	fmt.Printf("open %v fail, err : %v", err)
	//}
	//str := "hello word\n"
	//writer := bufio.NewWriter(writeFile)
	//for i := 0; i < 5; i++ {
	//	writer.WriteString(str)
	//}
	//// 刷盘
	//writer.Flush()
	//defer writeFile.Close()

	//content, newErr := ioutil.ReadFile(fileName)
	//if newErr != nil {
	//	fmt.Printf("open %v fail, err : %v", newErr)
	//}
	//fmt.Printf("content : %v\n", string(content))
	//
	//newFileName := "C:\\Users\\29465\\GolandProjects\\learning\\src\\file_\\test.txt"
	//// 写模式打开，清空之前的所有内容
	//writeFile, err := os.OpenFile(newFileName, os.O_WRONLY|os.O_TRUNC, 0666)
	//if err != nil {
	//	fmt.Printf("open %v fail, err : %v", err)
	//}
	//str := "hello word go\n"
	//writer := bufio.NewWriter(writeFile)
	//for i := 0; i < 10; i++ {
	//	writer.WriteString(str)
	//}
	//// 刷盘
	//writer.Flush()

	//newFileName := "C:\\Users\\29465\\GolandProjects\\learning\\src\\file_\\test.txt"
	//// 读写模式打开，追加
	//rwFile, err := os.OpenFile(newFileName, os.O_RDWR|os.O_APPEND, 0666)
	//if err != nil {
	//	fmt.Printf("open %v fail, err : %v", err)
	//}
	//reader := bufio.NewReader(rwFile)
	//for {
	//	str, err := reader.ReadString('\n')
	//	if err == io.EOF {
	//		break
	//	}
	//	fmt.Print(str)
	//}
	//str := "go go go\n"
	//writer := bufio.NewWriter(rwFile)
	//for i := 0; i < 10; i++ {
	//	writer.WriteString(str)
	//}
	//// 刷盘
	//writer.Flush()
	//defer rwFile.Close()

	//// 文件复制
	//data, err := ioutil.ReadFile(fileName)
	//if err != nil {
	//	fmt.Printf("read %v fail, error : %v\n", fileName, err)
	//}
	//writeFileName := "C:\\Users\\29465\\GolandProjects\\learning\\src\\file_\\test_copy.txt"
	//err = ioutil.WriteFile(writeFileName, data, 0666)
	//if err != nil {
	//	fmt.Printf("write %v fail, error : %v\n", writeFileName, err)
	//}

	//_, err := copyFile("C:\\Users\\29465\\GolandProjects\\learning\\src\\file_\\img2.png", "C:\\Users\\29465\\GolandProjects\\learning\\src\\file_\\img1.png")
	//if err != nil {
	//	fmt.Printf("copy fail, err : %v\n", err)
	//} else {
	//	fmt.Println("copy success")
	//}
	//defer writeFile.Close()

	//Count()

	// 获取调用时传参
	//fmt.Printf("args : %v\n", os.Args)
	//for i, arg := range os.Args {
	//	fmt.Printf("args[%v] : %v\n", i, arg)
	//}

	var user string
	var pwd string
	var host string
	var port int
	// 接收 -u 后面的参数值
	// "u" : 指定 -u 参数
	// "" : 默认值
	// "empty user" : 提示信息
	flag.StringVar(&user, "u", "", "user name")
	flag.StringVar(&pwd, "pwd", "", "password")
	flag.StringVar(&host, "h", "localhost", "local host")
	flag.IntVar(&port, "p", 3306, "port")

	// 解析参数
	flag.Parse()

	fmt.Printf("user : %v, pwd : %v, host : %v, port : %v\n", user, pwd, host, port)

}

// 判断文件是否存在
func fileExists(file string) (bool, error) {
	_, err := os.Stat(file)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, nil
}

// 拷贝文件
func copyFile(dest string, src string) (written int64, err error) {
	srcFile, err := os.Open(src)
	if err != nil {
		fmt.Printf("open file error : %v\n", err)
	}
	reader := bufio.NewReader(srcFile)
	defer srcFile.Close()
	// 使用读取和创建模式
	destFile, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE, 0666)
	if err != nil {
		fmt.Printf("open %v fail, err : %v", err)
	}
	writer := bufio.NewWriter(destFile)
	defer destFile.Close()
	return io.Copy(writer, reader)
}

type CharCount struct {
	lowerCharCount int
	upperCharCount int
	numCount       int
	spaceCount     int
	otherCount     int
}

func Count() {
	file, err := os.Open("C:\\Users\\29465\\GolandProjects\\learning\\src\\file_\\count.txt")
	if err != nil {
		fmt.Printf("open fail, err : %v\n", err)
	}
	reader := bufio.NewReader(file)
	charCount := CharCount{}
	for {
		str, err := reader.ReadString('\n')
		for _, c := range str {
			switch {
			case c >= 'a' && c <= 'z':
				charCount.lowerCharCount++
			case c >= 'A' && c <= 'Z':
				charCount.upperCharCount++
			case c == ' ' || c == '\t':
				charCount.spaceCount++
			case c >= '0' && c <= '9':
				charCount.numCount++
			default:
				charCount.otherCount++
			}
		}
		if err == io.EOF {
			break
		}
	}
	fmt.Printf("lowerCharCount : %v, upperCharCount : %v, numCount : %v, spaceCount : %v, otherCount : %v\n", charCount.lowerCharCount, charCount.upperCharCount, charCount.numCount, charCount.spaceCount, charCount.otherCount)

}
