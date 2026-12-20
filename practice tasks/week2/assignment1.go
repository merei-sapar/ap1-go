package main

import "fmt"

type Member_Assignment struct {
	ID    int
	Name  string
	Email string
}

type Registry struct {
	int
}

func output() {
	m_a := Member_Assignment{ID: 0, Name: "Kirill", Email: "kirya@gmail.com"}
	fmt.Printf("%+v\n", m_a)

}
