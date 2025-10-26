package main

import "fmt"

func main () {
	var name [3]string

	name[0] = "Arya"
	name[1] = "Julianda"

	fmt.Println(name,name[2])

	var age = [3]int8 {
		20,
		21,
	}

	age[2] = 22

	fmt.Println(age,len(age))
}