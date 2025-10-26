package main

import "fmt"

func main() {
	aku := "Arya"
	
	if (aku == "Arya" || aku == "Julianda"  ) {
		fmt.Println(aku)
	} else {
		fmt.Println("bukan aku")
	}

	if length := len(aku); length > 5 {
		fmt.Println("Nama Terlalu panjang")
	}
		
}