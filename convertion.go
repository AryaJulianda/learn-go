package main

import "fmt"

func main() {
	var nilai32 int32 = 32768
	var nilai64 int64 = int64(nilai32)
	var nilai16 int16 = int16(nilai64) // overflow nilai : balik lagi ke nilai minimum saat menyentuh batas

	fmt.Println(nilai32,nilai64,nilai16)

	var name string = "Arya Julianda"
	var Abyte uint8 = name[0] // byte = uint8
	var Astring = string(Abyte) 

	fmt.Println(name)
	fmt.Println(Abyte)
	fmt.Println(Astring)

}