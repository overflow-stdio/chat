package main

import "fmt"

type Detail struct {
}

func main() {

	key := ""
	loop := true

	balance := 10000.0
	money := 0.0
	note := ""
	detail := "收支\t账户金额\t收支金额\t说明\n"
	hasDetail := false

	for loop == true {
		fmt.Printf("-------------------\n")
		fmt.Printf("收支记账软件\n")
		fmt.Printf("1、收支明细\n")
		fmt.Printf("2、登记收入\n")
		fmt.Printf("3、登记支出\n")
		fmt.Printf("4、退出软件\n")
		fmt.Printf("请选择输入1-4：")

		fmt.Scanln(&key)

		switch key {
		case "1":
			fmt.Printf("收支明细\n")
			if hasDetail == false {
				fmt.Printf("当前没有收支明细...\n")
			} else {
				fmt.Printf(detail)
			}
		case "2":
			fmt.Printf("登记收入\n")
			fmt.Printf("本次收入金额：")
			fmt.Scanln(&money)
			fmt.Printf("本次收入说明：")
			fmt.Scanln(&note)
			if money <= 0 {
				fmt.Printf("输入的金额应该是正数")
				continue
			}
			balance += money
			detail += fmt.Sprintf("%v\t%v\t\t%v\t\t%v\t\n", "收入", balance, money, note)
			hasDetail = true
		case "3":
			fmt.Printf("登记支出\n")
			fmt.Printf("本次支出金额：")
			fmt.Scanln(&money)
			fmt.Printf("本次支出说明：")
			fmt.Scanln(&note)
			if money <= 0 {
				fmt.Printf("输入的金额应该是正数")
				continue
			}
			if money > balance {
				fmt.Printf("余额不足\n")
				break
			}
			balance -= money
			detail += fmt.Sprintf("%v\t%v\t\t%v\t\t%v\t\n", "支出", balance, money, note)
			hasDetail = true
		case "4":
			fmt.Printf("你确定要退出吗？y/n\n")
			choice := ""
			for choice != "y" {
				fmt.Scanln(&choice)
				if choice == "y" || choice == "n" {
					break
				}
				fmt.Printf("你的输入有误，请重新输入 y/n\n")
			}
			if choice == "y" {
				loop = false
				fmt.Printf("退出软件\n")
			}
		default:
			fmt.Printf("请输入正确信息")
		}
	}
}
