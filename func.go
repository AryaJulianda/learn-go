package main

import "fmt"

func main() {
	result := sayHello("Arya")
	fmt.Println(result)
	firstName,lastName := getFullname()
	fmt.Println(firstName,lastName)

	fn,_ := getFullname()
	fmt.Println(fn)
}

func sayHello(name string) string {
	return  "Hello " + name
}

func getFullname() (string,string){
	return "Arya","Julianda"
}