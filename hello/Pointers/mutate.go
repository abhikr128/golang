package main

import "fmt"

func mutateValue() {
	age := 32

	agePointer := &age

	fmt.Println("Age :", *agePointer)

	editAgeToAdultAge(agePointer)
	fmt.Println(age)
}
func editAgeToAdultAge(age *int) {
	// return *age - 14
	*age = *age - 14
}
