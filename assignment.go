package main

import (
	"errors"
	"fmt"
)

func Discount(age int) (int, error) {
	if age < 0 {
		return 0, errors.New("Your age must be a positive number")
	}
	switch {
	case age > 0 && age < 18:
		return 50, nil
	case age >= 18 || age < 65:
		return 0, nil
	default:
		return 30, nil
	}
}

func predict() {
	for i := 0; i < 3; i++ {
		defer fmt.Print(i, " ")
	}
	fmt.Print("start ")
}
