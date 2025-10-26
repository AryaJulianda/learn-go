package main

import "fmt"

func main() {
	var result any = returnValue();
	var resultString string = result.(string);
	// var resultInt int = result.(int); // error

	fmt.Println(resultString)
	// fmt.Println(resultInt)
}


func returnValue() any {
	return "Ini String"
}