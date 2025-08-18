package main

import (
	"fmt"
	"math"
)

const inflationRate = 6.5

func main() {

	var principalAmount float64
	var rate float64
	var years float64

	// fmt.Print("Principal Amount : ")
	outputText("Principal Amount : ")
	fmt.Scan(&principalAmount)

	// fmt.Print("Rate : ")
	outputText("Rate : ")
	fmt.Scan(&rate)

	// fmt.Print("Years : ")
	outputText("Years : ")
	fmt.Scan(&years)

	totalAmount, inflatedAmount := futureValues(principalAmount, rate, years)
	// totalAmount := principalAmount * math.Pow((1+rate/100), years)
	// inflatedAmount := totalAmount / (1 + inflationRate/100)

	formattedTA := fmt.Sprintf("Total Amount : %.2f\n", totalAmount)
	formattedITA := fmt.Sprintf("Inflated Amount : %.2f\n", inflatedAmount)

	// fmt.Println("Total Amount : ", totalAmount)
	// fmt.Println("Inflated Amount : ", inflatedAmount)

	// OR
	fmt.Print(formattedTA, formattedITA)

}

func outputText(text string) {
	fmt.Print(text)
}

func futureValues(principalAmount, rate, years float64) (TA float64, ITA float64) {
	TA = principalAmount * math.Pow((1+rate/100), years)
	ITA = TA / (1 + inflationRate/100)
	return TA, ITA
	//return
}
