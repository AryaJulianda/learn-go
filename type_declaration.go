package main

import "fmt"

func main() {
	type noKTP = string

	var no = "1233445353456"

	var noKtp noKTP = noKTP(no);

	fmt.Println(no,noKtp)
}