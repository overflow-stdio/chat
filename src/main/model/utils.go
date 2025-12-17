package model

import "fmt"

func init() {
	fmt.Println("util init()...")
}

var HeroName string = "宋江"

func Cal(n1 float64, n2 float64, op byte) float64 {
	var ret float64
	switch op {
	case '+':
		ret = n1 + n2
	case '-':
		ret = n1 - n2
	case '*':
		ret = n1 * n2
	case '/':
		ret = n1 / n2
	default:
		fmt.Println("符号有误")
	}
	return ret
}
