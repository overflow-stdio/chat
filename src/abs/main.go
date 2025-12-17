package main

import "fmt"

type Account struct {
	AccountNo string
	Pwd       string
	Balance   float64
}

func (account *Account) Deposite(money float64, pwd string) {
	if pwd != account.Pwd {
		fmt.Printf("pwd is not correct")
		return
	}
	if money <= 0 {
		fmt.Printf("money can not be negative number")
		return
	}
	account.Balance += money
	fmt.Printf("deposite sucessfully")
}

func (account *Account) WithDraw(money float64, pwd string) {
	if pwd != account.Pwd {
		fmt.Printf("pwd is not correct")
		return
	}
	if money > account.Balance {
		fmt.Printf("not enough")
		return
	}
	account.Balance -= money
	fmt.Printf("withDraw sucessfully")
}

func (account *Account) QueryBalance(pwd string) {
	if pwd != account.Pwd {
		fmt.Printf("pwd is not correct")
		return
	}
	fmt.Printf("balance : %v\n", account.Balance)
}

func main() {
	account := Account{
		AccountNo: "888888",
		Pwd:       "123456",
		Balance:   300000,
	}
	account.Deposite(300, "123456")
	account.QueryBalance("123456")
	account.WithDraw(300000, "123456")
	account.QueryBalance("123456")
}
