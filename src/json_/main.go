package main

import (
	"encoding/json"
	"fmt"
)

type Person struct {
	Name string `json:"name"` // 通过反射来实现
	Age  int    `json:"age"`
}

func testStruct() {
	p := Person{"Tom", 24}
	data, err := json.Marshal(&p)
	if err != nil {
		fmt.Printf("json.Marshal, error : %v\n")
	}
	fmt.Printf("p : %v\n", string(data))
	var pCopy Person
	err = json.Unmarshal([]byte(data), &pCopy)
	if err != nil {
		fmt.Printf("Unmarshal fail, err : %v\n", err)
	} else {
		fmt.Printf("pCopy : %v\n", pCopy)
	}
}

func testMap() {
	var myMap map[string]interface{}
	myMap = make(map[string]interface{})
	myMap["name"] = "Jack"
	myMap["age"] = 25

	data, err := json.Marshal(myMap)
	if err != nil {
		fmt.Printf("json.Marshal, error : %v\n")
	}
	fmt.Printf("p : %v\n", string(data))
	var myMapCopy map[string]interface{}
	err = json.Unmarshal([]byte(data), &myMapCopy)
	if err != nil {
		fmt.Printf("Unmarshal fail, err : %v\n", err)
	} else {
		fmt.Printf("myMapCopy : %v\n", myMapCopy)
	}
}

func testSlice() {
	var slice []map[string]interface{}
	slice = make([]map[string]interface{}, 2)
	var myMap1 map[string]interface{}
	myMap1 = make(map[string]interface{})
	myMap1["name"] = "Jack"
	myMap1["age"] = 25
	var myMap2 map[string]interface{}
	myMap2 = make(map[string]interface{})
	myMap2["name"] = "Tom"
	myMap2["age"] = 24
	slice[0] = myMap1
	slice[1] = myMap2

	data, err := json.Marshal(slice)
	if err != nil {
		fmt.Printf("json.Marshal, error : %v\n")
	}
	fmt.Printf("p : %v\n", string(data))

	var sliceCopy []map[string]interface{}
	err = json.Unmarshal([]byte(data), &sliceCopy)
	if err != nil {
		fmt.Printf("Unmarshal fail, err : %v\n", err)
	} else {
		fmt.Printf("sliceCopy : %v\n", sliceCopy)
	}
}

func testFloat64() {
	var f float64 = 3.14

	// 对基本数据类型序列化
	data, err := json.Marshal(&f)
	if err != nil {
		fmt.Printf("json.Marshal, error : %v\n")
	}
	fmt.Printf("p : %v\n", string(data))
}

func main() {
	// 对结构体，map，切片进行序列化
	//testStruct()
	//testMap()
	testSlice()
	//testFloat64()
}
