package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	con, err := net.Dial("tcp", "127.0.0.1:8888")
	if err != nil {
		fmt.Printf("dial err : %v\n", err)
	}
	fmt.Printf("con : %v\n", con)
	reader := bufio.NewReader(os.Stdin)
	for true {
		line, err := reader.ReadString('\n')
		fmt.Printf("line : %v\n", line)
		if err != nil {
			fmt.Printf("readString err : %v\n", err)
		}
		line = strings.Trim(line, "\r\n")
		if line == "exit" {
			fmt.Printf("客户端退出")
			break
		}
		n, err := con.Write([]byte(line))
		if err != nil {
			fmt.Printf("write err : %v\n", err)
		}
		fmt.Printf("byte num : %v\n", n)
	}
}
