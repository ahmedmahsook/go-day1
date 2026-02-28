package main

import "fmt"

func main() {
	n := 7 

	a := 0
	b := 1

	for i := 0; i < n; i++ {
		fmt.Print(a, " ")

		next := a + b
		a = b
		b = next
	}
}