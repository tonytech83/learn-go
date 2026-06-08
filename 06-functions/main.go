package main

import (
	"errors"
	"fmt"
)

type Country struct {
	name        string
	capital     string
	foundedYear int
	population  int
}

func main() {
	// Executed at the end of the execution of func
	defer fmt.Println("Presentation has ended!")

	bulgaria := Country{name: "Bulgaria", capital: "Sofia", foundedYear: 681, population: 7000000}

	info, error := getCountryInfo(bulgaria)
	presentation, err := bulgaria.getPresentation()

	if error != nil {
		fmt.Println(error)
	} else {
		fmt.Println(info)
	}

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(presentation)
	}
}

func getCountryInfo(country Country) (string, error) {
	if country.population < 10000 {
		return "", errors.New("error - too low population for country!")
	}

	presentation := fmt.Sprintf(
		`%s has a capital %s, is founded in %d year and has a population of %d people.`,
		country.name,
		country.capital,
		country.foundedYear,
		country.population,
	)

	return presentation, nil
}

// func is attached to the struct!
// this is called method of this struct
func (country Country) getPresentation() (string, error) {
	if country.population < 10000 {
		return "", errors.New("error - too low population for country!")
	}

	presentation := fmt.Sprintf(
		`%s has a capital %s, is founded in %d year and has a population of %d people.`,
		country.name,
		country.capital,
		country.foundedYear,
		country.population,
	)

	return presentation, nil
}
