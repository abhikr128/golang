package main

import "fmt"

func swtch_cse() {
	var amount float64 = 1000.0

	fmt.Println("Welcome to the GO Bank!")

	for {
		fmt.Println("What do you want to do?")
		fmt.Println("1.Check balance")
		fmt.Println("2.Deposit money")
		fmt.Println("3.Withdraw money")
		fmt.Println("4.Exit")

		var choice int
		fmt.Print("Your choice : ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			fmt.Println("Your balance is: ", amount)
		case 2:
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

		case 3:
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

		default:
			fmt.Println("GoodBye! Have a nice day.")
			fmt.Println(("Thank you for choosing GO Bank!"))
			//break
			return
		}

	}

}
