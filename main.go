package main

import (
	"fmt"
	"math"
)

func main() {
	var result float64
	var num float64
	var operation string
	var mkeys float64

	fmt.Print("write number 1 : ")
	fmt.Scan(&result)

	for {
		fmt.Print("choose operation (+, -, *, /, sqrt, =, pow, сlear, MR, MC, M+, M-): ")
		fmt.Scan(&operation)

		if operation == "=" {
			fmt.Println("result:", result)
			continue
		}

		if operation == "sqrt" {
			result = math.Sqrt(result)
			fmt.Println("result:", result)
			continue
		}

		if operation == "pow" {
			fmt.Print("Write Pow:")
			fmt.Scan(&num)
			result = math.Pow(result, num)
			fmt.Println("result:", result)
			continue
		}

		fmt.Print("write number : ")
		fmt.Scan(&num)

		switch operation {
		case "MC":
			mkeys = 0 
			fmt.Println("memory cleared")
		case "MR":
			result = mkeys
			fmt.Println( result)
		case "M+":
			mkeys += result 
			fmt.Println( mkeys)
		case "M-":
			mkeys -= result 
			fmt.Println( mkeys)
		
		case "+":
			result += num
		case "-":
			result -= num
		case "*":
			result *= num
		case "/":
			result /= num
		default:
			fmt.Println("unknown operation")
		}
	}
}
