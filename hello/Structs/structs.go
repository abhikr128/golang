package main

import "fmt"

// int string bool Person Contact Address Employee
type Person struct {
	firstName string
	lastName  string
	age       int
}
type Contact struct {
	Email string
	Phone string
}
type Address struct {
	House_No int
	Area     string
	State    string
}
type Employee struct {
	Person_Details Person
	Person_Contact Contact
	Person_Address Address
}

func main() {
	var abhi Person
	//fmt.Println("Person Abhishek: ", abhi)

	abhi.firstName = "Abhishek"
	abhi.lastName = "Kumar"
	abhi.age = 26

	fmt.Println("Person Abhishek: ", abhi)

	//2nd Method
	person1 := Person{
		firstName: "Abhimanyu",
		lastName:  "Kumar",
		age:       27,
	}
	fmt.Println("Person Person1: ", person1)

	//3rd Method using new keyword
	var person2 = new(Person)
	person2.firstName = "Anmol"
	person2.lastName = "Kumar"
	person2.age = 26

	fmt.Println("Person Person2: ", person2)

	var employee1 Employee
	employee1.Person_Details = Person{
		firstName: "Abhishek",
		lastName:  "Kumar",
		age:       26,
	}
	employee1.Person_Contact.Email = "kr.abhi@gmail.com"
	employee1.Person_Contact.Phone = "7218803565"

	employee1.Person_Address = Address{
		House_No: 15,
		Area:     "Chhatarpur",
		State:    "Delhi",
	}
	fmt.Println("Employee 1: ", employee1)
}
