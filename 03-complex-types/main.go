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

	// Map
	populationMap := map[string]int{
		"Sofia":   1300000,
		"Plovdiv": 350000,
		"Varna":   335000,
	}

	fmt.Println(populationMap)

	// Struct
	type Country struct {
		name          string
		capital       string
		foundedYear   int
		largestCities map[string]int
	}

	bulgaria := Country{name: "Bulgaria", capital: "Sofia", foundedYear: 681, largestCities: populationMap}

	fmt.Println(bulgaria)
}
