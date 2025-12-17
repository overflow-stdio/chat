package main

import (
	"fmt"
	"math/rand"
	"sort"
	"time"
)

type Hero struct {
	Name string
	age  int
}

type HeroSlice []Hero

// 为了能使用系统的 sort，需要实现 Interface 接口
func (receiver HeroSlice) Len() int {
	return len(receiver)
}

// 按照年龄从小到大排序
func (receiver HeroSlice) Less(i, j int) bool {
	return receiver[i].age < receiver[j].age
}

func (receiver HeroSlice) Swap(i, j int) {
	receiver[i], receiver[j] = receiver[j], receiver[i]
}

type Monkey struct {
	Name string
}

// 继承 is a
type LittleMonkey struct {
	Monkey
}

type Fly interface {
	fly()
}

type Swim interface {
	swim()
}

// 接口 like a
// 接口是继承的补充
func (this *LittleMonkey) fly() {
	fmt.Printf("%v fly\n", this.Name)
}

func (this *LittleMonkey) swim() {
	fmt.Printf("%v swim\n", this.Name)
}

func main() {
	var sliceArray = []int{2, 3, 5, 8, 3, 7, 5}
	sort.Ints(sliceArray)
	fmt.Printf("sliceArray : %v\n", sliceArray)

	rand.Seed(time.Now().UnixNano())
	var heroes HeroSlice
	heroes = make(HeroSlice, 0)
	for i := 0; i < 10; i++ {
		hero := Hero{
			Name: fmt.Sprintf("name%d", rand.Intn(100)),
			age:  rand.Intn(100),
		}
		heroes = append(heroes, hero)
	}
	sort.Sort(heroes)
	for _, hero := range heroes {
		fmt.Println(hero)
	}

	var lm LittleMonkey
	lm.Name = "monkey"
	lm.swim()
	lm.fly()
}
