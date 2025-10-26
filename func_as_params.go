package main

import "fmt"

func main() {
	filterName("Arya", doFilter)
}

type DoFilter func(string) string /// alias buat tipe data func doFilter

func filterName(name string, doFilter DoFilter) {
	fmt.Println("Hello ", doFilter(name))
}

func doFilter(name string) string {
	if (name == "Anjing"){
		return "***"
	} else {
		return name
	}
}