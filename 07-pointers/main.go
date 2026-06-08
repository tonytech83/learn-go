package main

import (
	"fmt"
)

type Country struct {
	name        string
	capital     string
	foundedYear int
	population  int
}

func main() {
	bulgaria := Country{name: "Bulgaria", capital: "Sofia", foundedYear: 681, population: 7000000}

	fmt.Println(bulgaria.population)

	// increasePopulation(&bulgaria, 100000)
	bulgaria.increasePopulation(50000)
	fmt.Println(bulgaria.population)
}

// func increasePopulation(country *Country, value int) {
// 	country.population += value
// }

func (country *Country) increasePopulation(value int) {
	country.population += value
}
