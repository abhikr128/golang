package main

import (
	"fmt"
	"math"
)

func main() {
	Fibo(12)

	const inflationRate = 2.5
	var principalAmount float64 = 1000
	intrestRate := 5.5
	years := 10.0

	expectedAmount := principalAmount * math.Pow(1+intrestRate/100, years)
	inflatedAmount := expectedAmount / math.Pow(1+inflationRate/100, years)
	fmt.Println(expectedAmount, inflatedAmount)
}
