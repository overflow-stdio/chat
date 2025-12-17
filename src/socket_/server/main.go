package main

import (
	"fmt"
	"io"
	"net"
)

func process(con net.Conn) {
	defer con.Close()
	for {
		data := make([]byte, 100)
		n, err := con.Read(data)
		if err != nil {
			if err == io.EOF {
				fmt.Printf("client exit\n")
			} else {
				fmt.Printf("read err : %v\n", err)
			}
			return
		}
		fmt.Printf("data num : %v\n", n)
		dataString := string(data[:n])
		fmt.Printf("data : %v\n", dataString)
	}
}

func main() {
	fmt.Printf("server work\n")
	listen, err := net.Listen("tcp", "127.0.0.1:8888")
	if err != nil {
		fmt.Printf("listen err : %v\n", err)
		return
	}
	defer listen.Close()
	for {
		con, err := listen.Accept()
		if err != nil {
			fmt.Printf("accept err : %v\n", err)
			return
		} else {
			fmt.Printf("con : %v, ip : %v\n", con, con.RemoteAddr().String())
			process(con)
		}
	}
	fmt.Printf("listen : %v\n", listen)
}
