package main

import "fmt"

func main() {
	//Assignment from practice 1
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

	//Assignment 1
	m_a := Member{ID: 0, Name: "Kirill", Email: "kirya@gmail.com"}
	fmt.Printf("%+v\n", m_a)

	var reg Registry
	_ = reg.Add(Member{ID: 1, Name: "Alikhan", Email: "alikhan@example.com"})
	_ = reg.Add(Member{ID: 2, Name: "Dinara", Email: "dinara@example.com"})
	m, err := reg.FindByID(2)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Found a member:", m)

	k := map[string]int{"a": 1}

	val, ok := k["missing"] // Lookup missing key
	fmt.Println(val, ok)    // 0 false

	delete(k, "missing") // Safe no-op
	fmt.Println(len(k))

}
