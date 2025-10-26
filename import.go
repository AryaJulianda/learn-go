package main

import (
	"fmt"
	"learn-go/database"
	"learn-go/helper"
	_ "learn-go/internal" //untuk menangani pemanggilan package yang hanya di manfaatkan func init saja
)

func main() {
	fmt.Println(helper.SayHello("Arya"))
	// fmt.Println(helper.version)
	fmt.Println(database.GetDatabase())
}