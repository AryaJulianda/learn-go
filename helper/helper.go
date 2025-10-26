package helper

var version = "1.0.0" // tidak bisa digunakan diluar package, karena berawalan huruf kecil

func SayHello (name string) string {
	return "Hello " + name 
}