package main

import "fmt"

func sum(a, b int) int {
	return a + b
}

func substract(a, b int) int {
	return a - b
}

func multiply(a, b int) int {
	return a * b
}

func division(a, b int) int {
	if b == 0 {
		fmt.Println("Error: Division by zero is not allowed.")
		return 0
	}
	return a / b
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

func main() {
	var continueCalc int = 1
	var option int
	for continueCalc == 1 {
		clearScreen()
		fmt.Println("Welcome to Golang Calculator")
		fmt.Println("Select an option:")
		fmt.Println("1. Add")
		fmt.Println("2. Subtract")
		fmt.Println("3. Multiply")
		fmt.Println("4. Divide")
		fmt.Scanln(&option)

		fmt.Println("Enter first number:")
		var num1 int
		fmt.Scanln(&num1)

		fmt.Println("Enter second number:")
		var num2 int
		fmt.Scanln(&num2)

		switch option {
		case 1:
			fmt.Println("Result:", sum(num1, num2))
		case 2:
			fmt.Println("Result:", substract(num1, num2))
		case 3:
			fmt.Println("Result:", multiply(num1, num2))
		case 4:
			fmt.Println("Result:", division(num1, num2))
		default:
			fmt.Println("Invalid option")
		}

		fmt.Println("Do you want to do another operation? : 1 : yes, 0: no")
		fmt.Scanln(&continueCalc)

		if continueCalc != 1 {
			for continueCalc != 0 {
				fmt.Println("Invalid input. Please enter 1 for yes or 0 for no.")
				fmt.Scanln(&continueCalc)
			}
			fmt.Println("Thank you for using the calculator. Goodbye!")
			break
		}
	}

}
