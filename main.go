package main

//package with imports
import (
	"errors"

	"fmt"

	"strings"

	"loanapp/loan"
)

// divide function
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// loop function
func for_loop() {
	for i := 0; i < 3; i++ {
		fmt.Println(i)
	}
	n := 1
	for n < 100 {
		n *= 2
		fmt.Println(n)
	}
	for i, d := range []int{7, 0, -3} {
		fmt.Println(i, d)
	}
	for i := range 3 {
		fmt.Println(i)
	}
}

// main function(inputting results)
func main() {
	//go print
	fmt.Print(strings.ToUpper("go"))

	//divide output
	fmt.Println(divide(7, 2))

	//defer code
	defer fmt.Println("first deferred")
	defer fmt.Println("second deferred")
	x := 1
	defer fmt.Println("x =", x)
	x = 2
	fmt.Println("body")

	//for loop
	fmt.Println(for_loop)

	//inputting loanapp/loan and implementing code
	defer fmt.Println("done (deferred 1)")
	defer fmt.Println("closing report (deferred 2)")
	periods := []int{14, 0, -3, 45}
	for i, days := range periods {
		ok, msg := loan.ValidatePeriod(days)
		fmt.Printf("%d) %3d days -> valid=%t (%s)\n", i+1, days, ok, msg)
	}
	reader := "teacher"
	switch reader {
	case "student":
		fmt.Println("limit: 14 days")
	case "teacher":
		fmt.Println("limit: 30 days")
	default:
		fmt.Println("limit: 7 days")
	}
}
