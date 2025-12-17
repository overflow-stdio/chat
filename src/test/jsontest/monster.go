package jsontest

import (
	"encoding/json"
	"fmt"
	"os"
)

type Monster struct {
	Name string
	Age  int
}

func (m *Monster) Store() bool {
	mJson, err := json.Marshal(m)
	if err != nil {
		fmt.Printf("json.Marshal(m) fail, err : %v\n", err)
		return false
	}
	err = os.WriteFile("C:\\Users\\29465\\GolandProjects\\learning\\src\\json_\\m.txt", mJson, 0777)
	if err != nil {
		fmt.Printf("os.WriteFile fail, err : %v\n", err)
		return false
	}
	return true
}

func (m *Monster) ReStore() bool {
	mJson, err := os.ReadFile("C:\\Users\\29465\\GolandProjects\\learning\\src\\json_\\m.txt")
	if err != nil {
		fmt.Printf("os.ReadFile fail, err : %v\n", err)
		return false
	}
	err = json.Unmarshal(mJson, m)
	if err != nil {
		fmt.Printf("json.Unmarshal fail, err : %v\n", err)
		return false
	}
	return true
}
