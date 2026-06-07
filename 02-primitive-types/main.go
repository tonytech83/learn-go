package main

import (
	"fmt"
)

// variable without
var numOne int
var numTwo int = 10
var numThree float64
var test bool
var text string

func main() {
	fmt.Println(numOne)
	fmt.Println(numTwo)
	fmt.Println(numOne + numTwo)
	fmt.Println(numThree)
	fmt.Println(test)
	fmt.Println(text)

	// var hello string = "Hello World"
	// using := only in function
	hello := "Hello World"
	myNum := 155
	const pi = 3.14

	fmt.Println(hello)
	fmt.Println(myNum)
	fmt.Println(pi)
}
