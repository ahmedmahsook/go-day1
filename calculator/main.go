package main 

import "fmt"

func main(){
	 var num1,num2 float64
	 var operator string

	 fmt.Print("enter the first number: ")
	 fmt.Scan(&num1)

	 fmt.Print("enter the operator: ")
	 fmt.Scan(&operator)

	 
	 fmt.Print("enter the secont number: ")
	 fmt.Scan(&num2)


	switch operator{
	case "+":
		fmt.Println(num1+num2)
	case "-":
		fmt.Println(num1-num2)
	case "*":
		fmt.Println(num1*num2)
	case "/":
		fmt.Println(num1/num2)
	default:
		fmt.Println("invalid operator")
	}


}