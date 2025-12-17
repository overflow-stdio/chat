package model

import "fmt"

type Person struct {
	name   string
	age    int
	salary float64
}

func NewPerson(name string) *Person {
	if len(name) < 3 || len(name) > 10 {
		fmt.Println("name too short")
		return nil
	}
	return &Person{name: name}
}

func (person *Person) SetAge(age int) {
	if age < 0 || age >= 150 {
		fmt.Printf("param error")
		return
	} else {
		person.age = age
	}
}

func (person *Person) GetAge() int {
	return person.age
}

func (person *Person) SetSalary(salary float64) {
	if salary < 0 {
		fmt.Printf("param error")
		return
	} else {
		person.salary = salary
	}
}

func (person *Person) GetSalary() float64 {
	return person.salary
}

func (person *Person) String() string {
	return fmt.Sprintf("person : {name : %v, age : %v, salary : %v}\n", person.name, person.age, person.salary)
}
