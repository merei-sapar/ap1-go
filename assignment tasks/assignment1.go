package main

import (
	"errors"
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
