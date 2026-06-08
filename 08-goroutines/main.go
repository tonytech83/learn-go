package main

import (
	"fmt"
	"time"
)

func countPositiveNumbers(counter chan int) {
	for i := 0; i < 3; i++ {
		time.Sleep(1 * time.Second)
		counter <- i
	}
}

func countNegativeNumbers(counter chan int) {
	for i := 0; i > -3; i-- {
		time.Sleep(1 * time.Second)
		counter <- i
	}

	close(counter)
}

func main() {
	// Create chanel
	counter := make(chan int)

	go countPositiveNumbers(counter)
	go countNegativeNumbers(counter)

	for i := range counter {
		fmt.Println(i)
	}

}
