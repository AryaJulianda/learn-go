package main

import "fmt"

func main() {
	// isBlackList := func(name string) bool {
	// 	return name == "Anjing"
	// }

	registerUser("Anjing", func(name string) bool {
		return name == "Anjing"
	})
}

func registerUser(name string, isBlackList IsBlackList) {
	if(isBlackList(name) == true) {
		fmt.Println("Your blocked!", name)
		} else {
		fmt.Println("Welcome", name)
	}
}

type IsBlackList func(string) bool