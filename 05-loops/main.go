package main

import (
	"fmt"
)

func main() {
	for i := 1; i <= 10; i++ {
		fmt.Println(i)
	}

	num := 1
	for num < 10 {
		num++
	}
	fmt.Println("Number is:", num)

	evenNumbers := []int{2, 4, 6, 8, 10}
	for index, value := range evenNumbers {
		fmt.Println("Index: ", index, ", Value: ", value)
	}

	for i := 0; i < len(evenNumbers); i++ {
		fmt.Println("I: ", i, ", V: ", evenNumbers[i])
	}

	// infinity loop
	for {
		fmt.Println("test")
	}
}
