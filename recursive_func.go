package main

import "fmt"

func main() {
	fmt.Println(factorialLoop(10))
	fmt.Println(factorialRecursive(10))
}

func factorialLoop(number int) int {
	result := 1
	for i := number; i != 0; i-- {
		result *= i
	}

	return result
}

func factorialRecursive(number int) int {
	if(number == 1) {
		return 1
	} else {
	  return number * factorialRecursive(number-1)
	}
}
