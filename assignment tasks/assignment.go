package main

import (
	"errors"
	"fmt"
)

// rating func with float64
func ValidateRating(r float64) (bool, string) {
	if r >= 0.0 && r <= 5.0 {
		return true, "valid"
	}
	return false, "invalid"
}

// discount func
func Discount(age int) (int, error) {
	if age < 0 {
		return 0, errors.New("Your age must be a positive number")
	}
	switch {
	case age >= 0 && age < 18:
		return 50, nil
	case age >= 18 && age < 65:
		return 0, nil
	default:
		return 30, nil
	}
}

func main() {
	//ValidateRating assignment output
	fmt.Println(ValidateRating(4.2))
	fmt.Println(ValidateRating(6.2))

	//Discount assignment output
	fmt.Println(Discount(14))
	fmt.Println(Discount(-9))
	fmt.Println(Discount(66))
	fmt.Println(Discount(35))

	//predicting code from assignment (it will output start 2, 1, 0
	//because defer will reverse order, and because i starts with 0)
	for i := 0; i < 3; i++ {
		defer fmt.Print(i, " ")
	}
	fmt.Print("start ")
}
