package main

import (
	"errors"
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
