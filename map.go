package main

import (
	"fmt"
)

func main() {
	// var me map[string]string = map[string]string{}
	// me["name"] = "Arya"
	// me["age"] = "21"

	// me := make(map[string]string) 

	aku := map[string]string{
		"name" : "Arya",
		"age" : "21",
	}

	numbers := map[int]int{
		1 : 1,
		2 : 2,
	}

	fmt.Println(numbers);

	// fmt.Println(me);
	fmt.Println(aku);
	fmt.Println(aku["name"])
	fmt.Println(aku["kosong"])

	delete(aku,"age")

	fmt.Println(aku)
}