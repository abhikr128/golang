package main

import "fmt"

func main() {
	var array = [5]int{1, 12, 123, 1234, 12345}
	slice := array[1:4]

	fmt.Println("Array : ", array)
	fmt.Println("Slice : ", slice)

}
