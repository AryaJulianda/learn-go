package main

import "fmt"

func main(){
	varfunc := sayHello
	
	fmt.Println(varfunc("Ucup"))
}

func sayHello(name string) string {
	return "Hello" + name 
}
