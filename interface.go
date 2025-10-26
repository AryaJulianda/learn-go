package main

import "fmt"

func main() {
	person := Person{Name:"Arya"}
	sayHello(person)
}

type HasName interface{
	GetName() string
}

type Person struct{
	Name string
}

func sayHello(hasName HasName) {
	fmt.Println("Hello ", hasName.GetName())
}

func (person Person) GetName() string {
	return person.Name
}

