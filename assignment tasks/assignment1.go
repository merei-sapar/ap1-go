package main

import (
	"errors"
	"fmt"
)

type Member struct {
	ID    int
	Name  string
	Email string
}

type Registry struct {
	Members []Member
	byID    map[int]Member
}

type Finder interface {
	FindByID(int) (Member, error)
}

func (r *Registry) Add(m Member) error {
	if r.byID == nil {
		r.byID = make(map[int]Member)
	}
	if _, exists := r.byID[m.ID]; exists {
		return errors.New("We're not accepting duplicates")
	}

	r.Members = append(r.Members, m)
	r.byID[m.ID] = m
	return nil
}

func (r *Registry) FindByID(id int) (Member, error) {
	if r.byID == nil {
		return Member{}, errors.New("member not found")
	}
	m, exists := r.byID[id]
	if !exists {
		return Member{}, errors.New("member not found")
	}
	return m, nil
}

func main() {
	m_a := Member{ID: 0, Name: "Kirill", Email: "kirya@gmail.com"}
	fmt.Printf("%+v\n", m_a)

	var reg Registry
	_ = reg.Add(Member{ID: 1, Name: "Алихан", Email: "alikhan@example.com"})
	_ = reg.Add(Member{ID: 2, Name: "Динара", Email: "dinara@example.com"})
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
