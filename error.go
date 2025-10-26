package main

import (
	"errors"
	"fmt"
)

func main() {
	result, error := Pembagian(10,0)

	if error == nil {
		fmt.Println(result)
	} else {
		fmt.Println("Error:",error)
	}

}

func Pembagian(nilai int, pembagi int) (int, error) {
	if pembagi == 0 {
	  return 0, errors.New("Pembagi tidak boleh 0")
	} else {
		return nilai / pembagi, nil
	}
}