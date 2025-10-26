package main

import "fmt"

func main() {
	var months = [...]string {
		"January",
		"February",
		"March",
		"April",
		"Mei",
		"June",
		"July",
		"August",
		"September",
		"October",
		"November",
		"December",
	}

	fmt.Println(months)

	// Make slice from existing array

	var slice1 = months[4:7]

	fmt.Println("Slice 1", slice1)

	var slice2 = months[:7]

	fmt.Println("Slice 2", slice2)

	var slice3 = months[7:]

	fmt.Println("Slice 3", slice3)

	var slice4 = months[:]

	fmt.Println("Slice 4", slice4)

	// function slice

	// counting length of slice
	fmt.Println("Lenght Slice 1 :",len(slice1));

	// capacity of slice 1
	fmt.Println("Capacity Slice 1 :", cap(slice1));


	// append

	days := [...]string{"senin", "selasa", "rabu", "kamis", "jumat","sabtu", "minggu"}

	fmt.Println("Days :",days)

	weekend := days[5:];

	fmt.Println("Weekend :",weekend);

	weekend[0] = "saturday"

	fmt.Println("Updated Days after change in slice weekend :",days)

	libur := append(weekend,"cuti bersama", "tanggal merah")

	fmt.Println("libur", libur)

	fmt.Println("Updated Days after append in slices :",days)

	fmt.Println("-------------")

	var numberSlice []int8 = make([]int8, 2,5);

	numberSlice[0] = 1;
	numberSlice[1] = 1;

	fmt.Println("numberSlice", numberSlice)

	numberSlice2 := append(numberSlice,1)

	fmt.Println("numberSlice", numberSlice2)

		fmt.Println("-------------")

	copyWeekend := make([]string, len(weekend),cap(weekend))
	
	copy(copyWeekend,weekend) // (to,from)

	fmt.Println("Weekend", weekend)
	fmt.Println("Weekend Copy", copyWeekend)

	fmt.Println("-----------------")

	iniArray := [...]int{1,2,3,4}
	iniSlice := []int{1,2,3,4,5}

	fmt.Println(iniArray);
	fmt.Println(iniSlice);
}