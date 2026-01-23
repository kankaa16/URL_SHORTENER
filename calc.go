package main

import "fmt"

func add(a, b float64) float64 {
	return a + b
}

func subtract(a, b float64) float64 {
	return a - b
}

func multiply(a, b float64) float64 {
	return a * b
}

func divide(a, b float64) float64 {
	if b == 0 {
		fmt.Println("Cannot divide by ZERO")
		return 0
	}
	return a / b
}

func main() {
	for {
		var a, b float64
		var op string
		fmt.Println("\n-----CLI CALCULATOR-----\n ")
		fmt.Println("Enter First number : ")
		fmt.Scanln(&a)

		fmt.Println("Choose the operation (+, -, * , /) : ")
		fmt.Scanln(&op)

		fmt.Println("Enter Second number : ")
		fmt.Scanln(&b)

		var result float64
		switch op {
		case "+":
			result = add(a, b)
		case "-":
			result = subtract(a, b)
		case "*":
			result = multiply(a, b)
		case "/":
			result = divide(a, b)
		default:
			fmt.Println("Invalid Operator Selected!")
			continue
		}

		fmt.Println("Answer : ", result)

		var if_continue string
		fmt.Println("\nDo you want to continue (Y/N) ? ")
		fmt.Scanln(&if_continue)

		if if_continue != "Y" && if_continue != "y" {
			fmt.Println("BBye!")
			break
		}

	}
}
