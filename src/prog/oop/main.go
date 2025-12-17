package main

import "fmt"

type FamilyAccount struct {
	key       string
	loop      bool
	balance   float64
	money     float64
	note      string
	detail    string
	hasDetail bool
}

func (f FamilyAccount) ShowDetails() {
	fmt.Printf("收支明细\n")
	if f.hasDetail == false {
		fmt.Printf("当前没有收支明细...\n")
	} else {
		fmt.Printf(f.detail)
	}
}

func (f *FamilyAccount) Income() {
	fmt.Printf("登记收入\n")
	fmt.Printf("本次收入金额：")
	fmt.Scanln(&f.money)
	fmt.Printf("本次收入说明：")
	fmt.Scanln(&f.note)
	if f.money <= 0 {
		fmt.Printf("输入的金额应该是正数")
	} else {
		f.balance += f.money
		f.detail += fmt.Sprintf("%v\t%v\t\t%v\t\t%v\t\n", "收入", f.balance, f.money, f.note)
		f.hasDetail = true
	}
}

func (f FamilyAccount) Exit() {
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
		f.loop = false
		fmt.Printf("退出软件\n")
	}
}

func (f *FamilyAccount) Pay() {
	fmt.Printf("登记支出\n")
	fmt.Printf("本次支出金额：")
	fmt.Scanln(&f.money)
	fmt.Printf("本次支出说明：")
	fmt.Scanln(&f.note)
	if f.money <= 0 {
		fmt.Printf("输入的金额应该是正数")
		return
	}
	if f.money > f.balance {
		fmt.Printf("余额不足\n")
		return
	}
	f.balance -= f.money
	f.detail += fmt.Sprintf("%v\t%v\t\t%v\t\t%v\t\n", "支出", f.balance, f.money, f.note)
	f.hasDetail = true
}

func (f FamilyAccount) ShowMenu() {
	for f.loop == true {
		fmt.Printf("-------------------\n")
		fmt.Printf("收支记账软件\n")
		fmt.Printf("1、收支明细\n")
		fmt.Printf("2、登记收入\n")
		fmt.Printf("3、登记支出\n")
		fmt.Printf("4、退出软件\n")
		fmt.Printf("请选择输入1-4：")

		fmt.Scanln(&f.key)

		switch f.key {
		case "1":
			f.ShowDetails()
		case "2":
			f.Income()
		case "3":
			f.Pay()
		case "4":
			f.Exit()
		default:
			fmt.Printf("请输入正确信息")
		}
	}
}

func NewFamilyAccount() *FamilyAccount {
	return &FamilyAccount{
		balance: 10000.0,
		detail:  "收支\t账户金额\t收支金额\t说明\n",
		loop:    true,
	}
}

func main() {
	fa := NewFamilyAccount()
	fa.ShowMenu()
}
