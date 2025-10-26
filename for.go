package main

import "fmt"

func main() {
	// number := 1

	// for number <= 5 {
	// 	fmt.Println(number)
	// 	number++
	// }


	for number := 1 ;  number <= 5 ;number++ {
		fmt.Println(number)
	}

	names := []string{"Arya", "Julianda", "Ganteng"}
	me := map[string]string{
		"name" : "Arya Julianda",
		"age" : "21",
	}

	// for i := 0 ; i< len(names) ; i++ {
	// 	fmt.Println(names[i])
	// }

	// for range
	for _, name := range names {
		fmt.Println(name)
	}

	for x, val := range me {
		fmt.Println(x,val)
	}
	
}