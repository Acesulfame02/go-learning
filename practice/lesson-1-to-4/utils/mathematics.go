package utils

import (
	"errors"
	"strconv"
	"strings"
	"github.com/go-playground/validator/v10"

)

func HowManyTimes(number string, times string) (int, error) {

	x, err :=  strconv.Atoi(strings.TrimSpace(number))
	
	if err != nil {
		return 0, errors.New("Inerted Value not a number")
	}

	y, err := strconv.Atoi(strings.TrimSpace(times))
	
	if err != nil {
		return 0, errors.New("Inserted Value not a Number")
	}

	return x * y, nil
}


func APIMultiplication(number int, times int) (int, error) {
	validate := validator.New()
	
	u := NumericalValues{number,times}

	if err := validate.Struct(u); err != nil {
		return	0, errors.New("Inserted value isn't a number")
	}

	return number * times, nil
}
