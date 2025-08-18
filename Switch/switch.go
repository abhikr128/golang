package main

import (
	"fmt"
)

// func main() {
// 	switch time.Now().Weekday() {
// 	case time.Saturday, time.Sunday:
// 		fmt.Println("It's weekend")

//		default:
//			fmt.Println("It's workday")
//		}
//	}
func main() {
	WhoAmI := func(i interface{}) {
		switch i.(type) {
		case int:
			fmt.Println("It's an integer")
		case bool:
			fmt.Println("It's a boolean")
		case string:
			fmt.Println("It's a string")
		default:
			fmt.Println("other")
		}
	}

	WhoAmI(0.5)
}
