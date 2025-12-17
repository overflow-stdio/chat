package main

import (
	"fmt"
	"learning/src/progtwo/service"
)

type CustomerView struct {
	loop            bool
	choice          string
	customerService *service.CustomerService
}

func NewCustomerView() CustomerView {
	return CustomerView{
		loop:            true,
		choice:          "",
		customerService: service.NewCustomerService(),
	}
}

func (view CustomerView) List() {
	customers := view.customerService.List()
	fmt.Println("---客户列表---")
	if view.customerService.CustomerNum == 0 {
		fmt.Println("无客户信息")
	} else {
		fmt.Println("编号\t姓名\t性别\t年龄\t电话\t邮箱\t")
		for _, customer := range customers {
			fmt.Println(customer)
		}
	}
}

func (view *CustomerView) Add() {
	fmt.Println("请填写用户信息...")
	var name string
	var sex string
	var age int
	var phone string
	var email string
	fmt.Printf("客户Name:")
	fmt.Scanln(&name)
	fmt.Printf("客户Sex:")
	fmt.Scanln(&sex)
	fmt.Printf("客户Age:")
	fmt.Scanln(&age)
	fmt.Printf("客户Phone:")
	fmt.Scanln(&phone)
	fmt.Printf("客户Email:")
	fmt.Scanln(&email)
	view.customerService.Add(name, sex, age, phone, email)
	fmt.Println("添加成功")
}

func (view *CustomerView) Delete() {
	fmt.Println("请选择待删除用户...")
	var id int
	fmt.Printf("客户Id：")
	fmt.Scanln(&id)
	flag := view.customerService.Delete(id)
	if flag == true {
		fmt.Println("删除成功")
	} else {
		fmt.Println("删除失败")
	}
}

func (view *CustomerView) Update() {
	fmt.Println("请选择待修改用户...")
	var id int
	fmt.Printf("客户Id：")
	fmt.Scanln(&id)
	flag := view.customerService.Contain(id)
	if flag == false {
		fmt.Println("客户Id不存在")
		fmt.Println("更新失败")
		return
	}
	var name string
	var sex string
	var age int
	var phone string
	var email string
	fmt.Printf("客户Name:")
	fmt.Scanln(&name)
	fmt.Printf("客户Sex:")
	fmt.Scanln(&sex)
	fmt.Printf("客户Age:")
	fmt.Scanln(&age)
	fmt.Printf("客户Phone:")
	fmt.Scanln(&phone)
	fmt.Printf("客户Email:")
	fmt.Scanln(&email)
	view.customerService.Update(id, name, sex, age, phone, email)
	fmt.Println("更新成功")
}

func (view *CustomerView) MainView() {
	for view.loop == true {
		fmt.Println("---客户信息管理软件---")
		fmt.Println("1、添 加 客 户")
		fmt.Println("2、修 改 客 户")
		fmt.Println("3、删 除 客 户")
		fmt.Println("4、客 户 列 表")
		fmt.Println("5、退      出")
		fmt.Printf("请选择（1-5）：")
		fmt.Scanln(&view.choice)
		switch view.choice {
		case "1":
			view.Add()
		case "2":
			view.Update()
		case "3":
			view.Delete()
		case "4":
			view.List()
		case "5":
			view.loop = false
		default:
			fmt.Printf("输入有误，请重新选择（1-5）：")
		}
	}
	fmt.Println("退出系统")
}

func main() {
	customerView := NewCustomerView()
	customerView.MainView()
}
