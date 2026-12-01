package main

import (
	"fmt"
	"log"
	"example.com/utils"
)

func main() {

	log.SetPrefix("practice 1: ")
	log.SetFlags(0)
	/*
	order, err := utils.Order("")

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(order)
	*/

	//multiply, err := utils.HowManyTimes("","")
	/*
	multiply, err := utils.HowManyTimes("5","6")
	
	if err != nil {
		log.Fatal(err)
	}
	
	fmt.Println("Multiply value is: ", multiply)
	*/
	
	api_multiply, err := utils.APIMultiplication(5,6)

	if err != nil {
		log.Fatal(err)
	}
	
	fmt.Println("Multiply Value is: ", api_multiply)
}
