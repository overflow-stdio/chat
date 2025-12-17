package main

import (
	"testing"
)

func TestSub(t *testing.T) {
	res := sub(20, 10)
	if res != 10 {
		t.Fatalf("sub(20, 10) 执行错误，期望值：%v， 实际值：%v\n", 20, res)
	} else {
		t.Logf("sub(20, 10) 执行正确")
	}
}
