package main

import (
	"fmt"
)

func main() {
	// Array
	// var weekendArray [3]string
	// weekendArray[0] = "Friday"
	// weekendArray[1] = "Saturday"
	// weekendArray[2] = "Sunday"

	weekendArray := [3]string{"Friday", "Saturday", "Sunday"}

	fmt.Println(weekendArray)

	// Slice
	// var weekendSlice []string
	// weekendSlice = append(weekendSlice, "Friday", "Saturday", "Sunday")

	weekendSlice := []string{"Friday", "Saturday", "Sunday"}

	fmt.Println(weekendSlice, len(weekendSlice))
}
