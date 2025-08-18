package main

import (
	"fmt"

	"bank.com/fileops"                   //package built on our own
	"github.com/Pallinder/go-randomdata" //3rd party packages
)

const accountBalanceFile = "balance.txt"

func main() {
	//swtch_cse()
	var amount, err = fileops.GetFloatFromFile(accountBalanceFile)

	if err != nil {
		fmt.Println("ERROR")
		fmt.Println(err)
		fmt.Println("-------")
		//panic("Can't continue, sorry!")
	}

	fmt.Println("Welcome to the GO Bank!")
	fmt.Println("Reach us 24*7 at : ", randomdata.PhoneNumber())

	for {

		welcomePresent()

		var choice int
		fmt.Print("Your choice : ")
		fmt.Scan(&choice)

		if choice == 1 {
			fmt.Println("Your balance is: ", amount)
		} else if choice == 2 {
			fmt.Print("Amount deposit : ")
			var amountDeposit float64
			fmt.Scan(&amountDeposit)

			if amountDeposit <= 0 {
				fmt.Print("Invalid amount! You must deposit at least 1")
				//return
				continue
			}
			amount += amountDeposit
			fmt.Println("New Balance! Your updated balance : ", amount)
			fileops.WriteFloatToFile(amount, accountBalanceFile)
		} else if choice == 3 {
			fmt.Print("Amount withdrawl : ")
			var amountWithdrawl float64
			fmt.Scan(&amountWithdrawl)

			if amountWithdrawl <= 0 {
				fmt.Print("You have to withdraw atleast 1")
				//return
				continue
			}
			if amountWithdrawl > amount {
				fmt.Print(("You can't withdraw money more than you have."))
				//return
				continue
			}
			amount -= amountWithdrawl
			fmt.Println("New Balance! Your updated balance : ", amount)
			fileops.WriteFloatToFile(amount, accountBalanceFile)
		} else {
			fmt.Println("GoodBye! Have a nice day.")

			//return
			break
		}
	}
	fmt.Println("Thank you for choosing GO Bank!")
}
