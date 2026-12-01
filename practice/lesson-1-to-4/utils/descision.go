package utils

import (
	"fmt"
	"errors"
)

func Order(name string) (string, error) {

	if name == "" {
		return "", errors.New("No product has been set")
	}
	
	order := fmt.Sprintf("Product %v has been Selected", name)
	return order, nil
}
