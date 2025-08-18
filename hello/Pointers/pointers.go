package main

import "fmt"

func main() {
	age := 32
	mutateValue()
	// var agePointer *int

	agePointer := &age

	fmt.Println("Age :", *agePointer)

	getYears := getAdultAge(agePointer)
	fmt.Println(getYears)
}

func getAdultAge(age *int) int {
	return *age - 14
}
