package main

import "fmt"

type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

func struct_prototype() {
	b1 := Book{ID: 1, Title: "Learning GO", Author: "Jod Bodner", Year: 2024}
	b2 := Book{ID: 2, Title: "Let's go"}
	var b3 Book
	b3.ID = 3
	b3.Title = "Concurrency in GO"
	b4 := Book{4, "The Go Programming Language", "Donovan & Kernighan", 2015}
	fmt.Printf("%v\n", b1, b2, b3.ID, b3.Title, b4)
	b5 := b1
	b5.Title = "Copy"
	fmt.Println(b1.Title, "|", b5.Title)
	p := &b1
	p.Year = 2021
	fmt.Println(b1.Year)
	var s []int
	for i := 1; i <= 5; i++ {
		s = append(s, i*10)
		fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)

		nums := []int{10, 20, 30, 40, 50}
		part := nums[1:3]
		part[0] = 99
		fmt.Println(nums)
	}
}
