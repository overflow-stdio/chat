package jsontest

import "testing"

func TestStore(t *testing.T) {
	m := Monster{Name: "Tom", Age: 24}
	res := m.Store()
	if res == true {
		t.Logf("m.Store() 执行成功")
	} else {
		t.Fatalf("m.Store() 执行失败，期望是：%v，实际为：%v\n", true, res)
	}
}

func TestReStore(t *testing.T) {
	m := Monster{}
	res := m.ReStore()
	if res == true {
		t.Logf("m.ReStore() 执行成功，m : %v\n", m)
	} else {
		t.Fatalf("m.ReStore() 执行失败，期望是：%v，实际为：%v\n", true, res)
	}
}
