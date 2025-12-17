package main

import (
	"fmt"
	"sort"
)

func main() {
	// map 引用数据类型
	// 先声明再分配内存
	var map1 map[string]string
	map1 = make(map[string]string, 10)
	map1["n1"] = "sj"
	map1["n2"] = "ws"
	fmt.Printf("map1 : %v\n", map1)
	map1["n1"] = "ljy"
	fmt.Printf("map1 : %v\n", map1)
	// 如果删除的key不存在，那么也不会报错
	delete(map1, "n1")
	fmt.Printf("map1 : %v\n", map1)
	// map的查找
	val, ok := map1["n2"]
	if ok {
		fmt.Printf("map1[\"n\"] : %v\n", val)
	} else {
		fmt.Printf("not found\n")
	}

	map2 := make(map[string]string, 10)
	map2["c1"] = "bj"
	map2["c2"] = "tj"
	map2["c3"] = "sh"
	fmt.Printf("map2 : %v\n", map2)
	// 全部清空
	map2 = make(map[string]string)
	fmt.Printf("map2 : %v\n", map2)

	heroesMap := map[string]string{
		"h1": "sj",
		"h2": "ws", // , 不能少
	}
	fmt.Printf("hearoMap : %v\n", heroesMap)

	for k, v := range heroesMap {
		fmt.Printf("heroesMap[%s] : %s\n", k, v)
	}

	studentMap := make(map[string]map[string]string, 10)
	studentMap["1"] = make(map[string]string, 3)
	studentMap["1"]["name"] = "Tom"
	studentMap["1"]["sex"] = "male"
	studentMap["1"]["home"] = "bj"
	studentMap["2"] = make(map[string]string, 3)
	studentMap["2"]["name"] = "Jerry"
	studentMap["2"]["sex"] = "male"
	studentMap["2"]["home"] = "sh"
	fmt.Printf("studentMap : %v\n", studentMap)
	for id, stu := range studentMap {
		for k, v := range stu {
			fmt.Printf("studentMap[%s][%s] : %s\n", id, k, v)
		}
	}
	fmt.Printf("len(studentMap) : %v\n", len(studentMap))
	fmt.Printf("len(studentMap[\"1\"]) : %v\n", len(studentMap["1"]))

	// map切片
	var monsters []map[string]string
	// 为切片分配内存
	monsters = make([]map[string]string, 2)
	if monsters[0] == nil {
		// 为map分配内存
		monsters[0] = make(map[string]string)
		monsters[0]["name"] = "cow"
		monsters[0]["age"] = "200"
	}
	if monsters[1] == nil {
		monsters[1] = make(map[string]string)
		monsters[1]["name"] = "monkey"
		monsters[1]["age"] = "100"
	}
	// 扩容需要使用append
	m1 := map[string]string{
		"name": "dragon",
		"age":  "500",
	}
	monsters = append(monsters, m1)
	fmt.Printf("monsters : %v\n", monsters)

	map3 := make(map[int]int, 2)
	map3[1] = 30
	map3[10] = 100
	map3[2] = 20
	map3[5] = 50
	// 按照key排序
	// 将存储key组成的切片，对切片进行排序，按照切片顺序输出
	var keys []int
	for k, _ := range map3 {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	for _, v := range keys {
		fmt.Printf("map3[%d] : %d\n", v, map3[v])
	}

	// 引用传递
	modify(map3)
	fmt.Printf("map3 : %v\n", map3)

	// map可以动态扩容
	// slice需要使用append扩容
	students := make(map[int]Student, 10)
	stu1 := Student{1, "Tom", "sh"}
	students[0] = stu1
	stu2 := Student{2, "Jerry", "bj"}
	students[1] = stu2
	fmt.Printf("students : %v\n", students)
	for i, student := range students {
		fmt.Printf("student %d\n", i)
		fmt.Printf("student.Id : %v, student.Name : %v, student.Address : %v\n", student.Id, student.Name, student.Address)
	}
}

type Student struct {
	Id      int
	Name    string
	Address string
}

func modify(map1 map[int]int) {
	map1[1] = 10
}
