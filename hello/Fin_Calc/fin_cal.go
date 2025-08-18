package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	// var revenue float64
	// var expense float64
	// var taxRate float64

	// fmt.Print("Revenue : ")
	// fmt.Scan(&revenue)
	revenue, err := getUserInput("Revenue : ")

	if err != nil {
		fmt.Println(err)
		return
		// panic(err)
	}

	// fmt.Print("Expense : ")
	// fmt.Scan(&expense)
	expense, err := getUserInput("Expense : ")

	if err != nil {
		fmt.Println(err)
		return
	}

	// fmt.Print("Rate : ")
	// fmt.Scan(&taxRate)
	taxRate, err := getUserInput("Rate : ")

	if err != nil {
		fmt.Println(err)
		return
	}
	// if err1 != nil || err2 != nil || err3 != nil {
	// 	fmt.Println(err1)
	// 	return
	// }

	// ebt := revenue - expense
	// profit := ebt * (1 - taxRate/100)
	// ratio := ebt / profit
	ebt, profit, ratio := calculateFinance(revenue, expense, taxRate)

	fmt.Printf("EBT :- %.1f\n", ebt)
	fmt.Printf("Profit :- %.1f\n", profit)
	fmt.Printf("Ratio :- %.3f\n", ratio)
	storeResults(ebt, profit, ratio)

}
func storeResults(ebt, profit, ratio float64) {
	results := fmt.Sprintf("EBT : %.1f\nProfit : %.1f\nRatio : %.3f\n", ebt, profit, ratio)
	os.WriteFile("results.txt", []byte(results), 0644)
}

func calculateFinance(revenue, expense, taxRate float64) (float64, float64, float64) {
	ebt := revenue - expense
	profit := ebt * (1 - taxRate/100)
	ratio := ebt / profit
	return ebt, profit, ratio
}

func getUserInput(textInput string) (float64, error) {
	var userInput float64
	fmt.Print(textInput)
	fmt.Scan(&userInput)

	if userInput <= 0 {
		return 0, errors.New("value must be a positive number")
	}
	return userInput, nil
}
