package main

import (
	"fmt"
	"time"
)

func main() {
	currentDay := time.Now().Weekday()

	if currentDay > time.Monday {
		fmt.Println("The week has begun!")
	} else {
		fmt.Println("The week is over!")
	}

	if currentHour := time.Now().Hour(); currentHour == 22 {
		fmt.Println("Time for bed!")
	} else if currentHour == 8 {
		fmt.Println("Wake up!!!")
	} else {
		fmt.Println("Enjoy your day!")
	}

	// switch no need of break
	switch currentDay {
	case time.Monday:
		fmt.Println("Not again :(")
	case time.Friday:
		fmt.Println("Hello Friday!!!")
	case time.Saturday:
		fallthrough //
	case time.Sunday:
		fmt.Println("Relax!")
	default:
		fmt.Println("Work, work, work!")
	}

}
