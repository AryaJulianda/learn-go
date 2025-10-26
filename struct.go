package main

import "fmt"

type User struct {
	Name string
	Age int
}

func main() {
	var arya User
	arya.Name = "Arya Julianda"
	arya.Age = 20

	joko := User{
		Name: "Joko Anwar",
		Age: 30,
	}

	budi := User{"Budi Pekerti",40}

	fmt.Println(arya)
	fmt.Println(joko)
	fmt.Println(budi)
	budi.sayHello()
}

func (user User) sayHello() {
	fmt.Println("Hello", user.Name)
}

