package utils

import (
	"fmt"
)

func Variables() {

	var name string = "George"
	var number int = 5
	var price float64 = 9.74
	
	fmt.Println(name, number, price)
	// Go doesn't explicitly need variable type added.
}
