package main

import "fmt"

func main() {
	// member1 := Member{"Bandung",20,false}
	// member2 := member1

	var member1 Member = Member{"Bandung",20,false}
	var member2 *Member = &member1 // pointer : menggunakan member 1 sebagai references, bukan copy value

	member2.IsMerried = true // tidak merubah data member1, karena yang ada di member2 hanya ada salinan value dari member1 saja

	// member2 = &Member{"Jakarta",39,true}
	*member2 = Member{"Jakarta",39,true}


	fmt.Println("Member 1",member1) 
	fmt.Println("Member 2",member2)

	member3 := new(Member) //alternatif for create pointer to Struct dengan data kosong
	member4 := member3

	member4.Name = "GOBLOG"
	fmt.Println(member3,member4)

	member5 := member1

	changeName(&member5)
	fmt.Println(member5)
}

type Member struct {
	Name string
	Age int
	IsMerried bool
}

func changeName(member *Member) {
	member.Name = "Alex"
}