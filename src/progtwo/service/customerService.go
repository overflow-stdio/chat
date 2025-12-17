package service

import (
	"learning/src/progtwo/model"
)

type CustomerService struct {
	Customers   []model.Customer
	CustomerNum int
}

func (service *CustomerService) Add(name string, sex string, age int, phone string, email string) {
	service.CustomerNum++
	id := service.CustomerNum
	customer := model.NewCustomer(id, name, sex, age, phone, email)
	service.Customers = append(service.Customers, customer)
}

func (service *CustomerService) Delete(id int) bool {
	idx := -1
	for i, customer := range service.Customers {
		if customer.Id == id {
			idx = i
			break
		}
	}
	if idx != -1 {
		service.CustomerNum--
		service.Customers = append(service.Customers[:idx], service.Customers[idx+1:]...)
		return true
	}
	return false
}

func (service *CustomerService) Contain(id int) bool {
	idx := -1
	for i, customer := range service.Customers {
		if customer.Id == id {
			idx = i
			break
		}
	}
	if idx != -1 {
		return true
	}
	return false
}

func (service CustomerService) List() []model.Customer {
	return service.Customers
}

func (service *CustomerService) Update(id int, name string, sex string, age int, phone string, email string) {
	for i, customer := range service.Customers {
		if id == customer.Id {
			if name != "" {
				// 通过切片去修改
				service.Customers[i].Name = name
			}
			if sex != "" {
				service.Customers[i].Gender = sex
			}
			if age != 0 {
				service.Customers[i].Age = age
			}
			if phone != "" {
				service.Customers[i].Phone = phone
			}
			if email != "" {
				service.Customers[i].Email = email
			}
			break
		}
	}
}

func NewCustomerService() *CustomerService {
	return &CustomerService{
		Customers:   make([]model.Customer, 0),
		CustomerNum: 0,
	}
}
