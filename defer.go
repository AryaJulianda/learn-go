package main

import "fmt"

func main() {
	runApplication(true)
}

func runApplication(error bool) {
	defer logging()
	if error {
		panic("Ups Error")
	}
	fmt.Println("Run Application")
}

func logging() {
	fmt.Println("Call Logging")
	message := recover()

	fmt.Println("Terjadi Error", message)
}